package core

import (
	"context"
	"time"
)

// Scraper retrieves raw page content for a URL.
type Scraper interface {
	Scrape(ctx context.Context, url string) (ScrapeResult, error)
}

// Extractor transforms raw page content into structured data using a runtime schema.
type Extractor interface {
	Extract(ctx context.Context, input ExtractionInput) (map[string]any, error)
}

// Planner turns a free-form user request into scrape instructions.
type Planner interface {
	Plan(ctx context.Context, prompt string) (ScrapePlan, error)
}

// ReportFormatter converts structured outputs into markdown.
type ReportFormatter interface {
	ToMarkdown(ctx context.Context, input ReportInput) (string, error)
}

// Repository persists extracted records in storage.
type Repository interface {
	Init(ctx context.Context) error
	Save(ctx context.Context, record Record) error
	Close() error
}

// ScrapeResult captures content and optional metadata from a scraping step.
type ScrapeResult struct {
	URL  string
	HTML string
	Text string
}

// ExtractionInput is passed to the dynamic extractor implementation.
type ExtractionInput struct {
	URL        string
	HTML       string
	Text       string
	JSONSchema []byte
}

// ScrapePlan is produced from the user's prompt.
type ScrapePlan struct {
	UserPrompt  string
	TargetURLs  []string
	SearchHints []string
	Notes       string
}

type ReportInput struct {
	UserPrompt string
	SchemaJSON []byte
	Records    []Record
}

// Record is a storage-agnostic representation of extracted data.
type Record struct {
	ID            int64
	URL           string
	ScrapedAt     time.Time
	ExtractedData map[string]any
}
