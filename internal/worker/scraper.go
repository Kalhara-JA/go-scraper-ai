package worker

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"go-scraper-ai/internal/core"
)

// BasicScraper fetches a URL and parses content using goquery.
type BasicScraper struct {
	client *http.Client
}

func NewBasicScraper() *BasicScraper {
	return &BasicScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *BasicScraper) Scrape(ctx context.Context, url string) (core.ScrapeResult, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return core.ScrapeResult{}, fmt.Errorf("url is required")
	}
	slog.DebugContext(ctx, "scrape started", "url", url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return core.ScrapeResult{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "go-scraper-ai/0.1")

	resp, err := s.client.Do(req)
	if err != nil {
		return core.ScrapeResult{}, fmt.Errorf("fetch url: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return core.ScrapeResult{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	slog.DebugContext(ctx, "scrape response received", "url", url, "status_code", resp.StatusCode)

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return core.ScrapeResult{}, fmt.Errorf("parse html: %w", err)
	}
	html, err := doc.Html()
	if err != nil {
		return core.ScrapeResult{}, fmt.Errorf("serialize html: %w", err)
	}

	return core.ScrapeResult{
		URL:  url,
		HTML: html,
		Text: strings.TrimSpace(doc.Text()),
	}, nil
}
