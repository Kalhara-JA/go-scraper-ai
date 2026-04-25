package worker

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"go-scraper-ai/internal/core"
)

type Pool struct {
	Workers int

	Scraper   core.Scraper
	Extractor core.Extractor
	Repo      core.Repository
}

type FailedJob struct {
	URL   string
	Error string
}

type RunResult struct {
	Records    []core.Record
	FailedJobs []FailedJob
}

func (p *Pool) Run(ctx context.Context, urls []string, jsonSchema []byte) (*RunResult, error) {
	if p.Workers <= 0 {
		return nil, fmt.Errorf("workers must be greater than zero")
	}
	if p.Scraper == nil || p.Extractor == nil || p.Repo == nil {
		return nil, fmt.Errorf("scraper, extractor, and repository are required")
	}

	jobs := make(chan string)
	errCh := make(chan FailedJob, len(urls))
	recordCh := make(chan core.Record, len(urls))
	var wg sync.WaitGroup

	for i := 0; i < p.Workers; i++ {
		workerID := i + 1
		wg.Add(1)
		go func() {
			defer wg.Done()
			slog.DebugContext(ctx, "worker started", "worker_id", workerID)
			for url := range jobs {
				record, err := p.processURL(ctx, url, jsonSchema)
				if err != nil {
					slog.ErrorContext(ctx, "worker failed url", "worker_id", workerID, "url", url, "error", err)
					errCh <- FailedJob{
						URL:   url,
						Error: err.Error(),
					}
					continue
				}
				slog.DebugContext(ctx, "worker completed url", "worker_id", workerID, "url", record.URL)
				recordCh <- record
			}
		}()
	}

	for _, url := range urls {
		select {
		case <-ctx.Done():
			close(jobs)
			wg.Wait()
			return nil, ctx.Err()
		case jobs <- url:
			slog.DebugContext(ctx, "queued url job", "url", url)
		}
	}

	close(jobs)
	wg.Wait()
	close(errCh)
	close(recordCh)

	failedJobs := make([]FailedJob, 0, len(urls))
	for failed := range errCh {
		failedJobs = append(failedJobs, failed)
	}

	records := make([]core.Record, 0, len(urls))
	for record := range recordCh {
		records = append(records, record)
	}

	if len(failedJobs) > 0 {
		slog.WarnContext(ctx, "worker pool finished with partial failures", "jobs", len(urls), "records", len(records), "failed_jobs", len(failedJobs))
	} else {
		slog.InfoContext(ctx, "worker pool finished", "jobs", len(urls), "records", len(records))
	}

	return &RunResult{
		Records:    records,
		FailedJobs: failedJobs,
	}, nil
}

func (p *Pool) processURL(ctx context.Context, url string, jsonSchema []byte) (core.Record, error) {
	scrapeResult, err := p.Scraper.Scrape(ctx, url)
	if err != nil {
		return core.Record{}, err
	}

	extracted, err := p.Extractor.Extract(ctx, core.ExtractionInput{
		URL:        scrapeResult.URL,
		HTML:       scrapeResult.HTML,
		Text:       scrapeResult.Text,
		JSONSchema: jsonSchema,
	})
	if err != nil {
		return core.Record{}, err
	}

	record := core.Record{
		URL:           scrapeResult.URL,
		ScrapedAt:     time.Now().UTC(),
		ExtractedData: extracted,
	}
	if err := p.Repo.Save(ctx, record); err != nil {
		return core.Record{}, err
	}
	return record, nil
}
