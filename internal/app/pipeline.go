package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	genai "google.golang.org/genai"

	"go-scraper-ai/internal/ai"
	"go-scraper-ai/internal/config"
	"go-scraper-ai/internal/core"
	"go-scraper-ai/internal/db"
	"go-scraper-ai/internal/worker"
)

// Pipeline coordinates planning, scraping, extraction, persistence, and reporting.
type Pipeline struct {
	cfg config.Config
}

// RunInput defines one end-to-end pipeline invocation.
type RunInput struct {
	Prompt     string
	URLs       []string
	SchemaJSON []byte
	SchemaPath string
	Workers    int
	DBURL      string
}

// RunResult is the completed output from the pipeline invocation.
type RunResult struct {
	Provider     string
	Model        string
	URLs         []string
	RecordsSaved int
	Report       string
	Records      []core.Record
	FailedJobs   []worker.FailedJob
}

// NewPipeline constructs a reusable pipeline instance.
func NewPipeline(cfg config.Config) *Pipeline {
	return &Pipeline{cfg: cfg}
}

// Run executes one full scrape + extract + report cycle.
func (p *Pipeline) Run(ctx context.Context, in RunInput) (*RunResult, error) {
	if strings.TrimSpace(in.Prompt) == "" && len(in.URLs) == 0 {
		return nil, errors.New("provide prompt or urls")
	}

	schemaBytes, err := resolveSchema(in)
	if err != nil {
		return nil, err
	}

	dbURL := strings.TrimSpace(in.DBURL)
	if dbURL == "" {
		dbURL = p.cfg.DatabaseURL
	}
	if dbURL == "" {
		return nil, errors.New("db_url or DATABASE_URL is required")
	}

	provider, model, ollamaFallback, err := p.cfg.ResolveProvider()
	if err != nil {
		return nil, err
	}

	ollamaBaseURL := p.cfg.OllamaBaseURL
	if !ollamaFallback {
		ollamaBaseURL = ""
	}

	workersCount := in.Workers
	if workersCount <= 0 {
		workersCount = 2
	}

	if err := db.EnsureDatabase(ctx, dbURL); err != nil {
		return nil, fmt.Errorf("ensure database: %w", err)
	}
	repo, err := db.NewRepository(ctx, dbURL)
	if err != nil {
		return nil, fmt.Errorf("init repository: %w", err)
	}
	defer repo.Close()
	if err := repo.Init(ctx); err != nil {
		return nil, fmt.Errorf("init repository schema: %w", err)
	}

	geminiClient := p.newGeminiClient(ctx)
	planner := ai.NewPlannerService(geminiClient, model, ollamaBaseURL)
	extractor := ai.NewExtractorService(geminiClient, model, ollamaBaseURL)
	formatter := ai.NewReportFormatterService(geminiClient, model, ollamaBaseURL)
	scraper := worker.NewBasicScraper()

	urls := sanitizeURLs(in.URLs)
	if len(urls) == 0 {
		plan, err := planner.Plan(ctx, in.Prompt)
		if err != nil {
			return nil, fmt.Errorf("planner failed: %w", err)
		}
		urls = sanitizeURLs(plan.TargetURLs)
		if len(urls) == 0 {
			return nil, errors.New("planner returned no urls")
		}
	}
	urls = capURLs(urls, p.cfg.MaxURLsPerRun)

	pool := &worker.Pool{
		Workers:   workersCount,
		Scraper:   scraper,
		Extractor: extractor,
		Repo:      repo,
	}
	workerResult, err := pool.Run(ctx, urls, schemaBytes)
	if err != nil {
		return nil, fmt.Errorf("run worker pool: %w", err)
	}
	records := workerResult.Records
	failedJobs := workerResult.FailedJobs

	if len(records) == 0 {
		if len(failedJobs) == 0 {
			return nil, errors.New("no records produced")
		}
		return nil, fmt.Errorf("%d job(s) failed, first error: process %s: %s", len(failedJobs), failedJobs[0].URL, failedJobs[0].Error)
	}

	report, err := formatter.ToMarkdown(ctx, core.ReportInput{
		UserPrompt: in.Prompt,
		SchemaJSON: schemaBytes,
		Records:    records,
	})
	if err != nil {
		return nil, fmt.Errorf("markdown formatting failed: %w", err)
	}

	return &RunResult{
		Provider:     provider,
		Model:        model,
		URLs:         urls,
		RecordsSaved: len(records),
		Report:       report,
		Records:      records,
		FailedJobs:   failedJobs,
	}, nil
}

func (p *Pipeline) newGeminiClient(ctx context.Context) *genai.Client {
	if strings.TrimSpace(p.cfg.GeminiAPIKey) == "" {
		return nil
	}
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		Backend: genai.BackendGeminiAPI,
		APIKey:  p.cfg.GeminiAPIKey,
	})
	if err != nil {
		return nil
	}
	return client
}

func resolveSchema(in RunInput) ([]byte, error) {
	if len(in.SchemaJSON) > 0 {
		return in.SchemaJSON, nil
	}
	path := strings.TrimSpace(in.SchemaPath)
	if path == "" {
		return nil, errors.New("schema or schema_path is required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read schema_path: %w", err)
	}
	return data, nil
}

func sanitizeURLs(raw []string) []string {
	urls := make([]string, 0, len(raw))
	for _, u := range raw {
		trimmed := strings.TrimSpace(u)
		if trimmed != "" {
			urls = append(urls, trimmed)
		}
	}
	return urls
}

func capURLs(urls []string, maxURLs int) []string {
	if maxURLs <= 0 || len(urls) <= maxURLs {
		return urls
	}
	return urls[:maxURLs]
}

// ToJSONSchema converts API raw JSON payload into schema bytes.
func ToJSONSchema(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return nil
	}
	return []byte(raw)
}
