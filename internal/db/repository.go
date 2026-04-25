package db

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"path"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"go-scraper-ai/internal/core"
)

type Repository struct {
	pool *pgxpool.Pool
}

// EnsureDatabase creates the target database when it does not exist yet.
func EnsureDatabase(ctx context.Context, databaseURL string) error {
	targetName, adminURL, err := deriveAdminConnection(databaseURL)
	if err != nil {
		return err
	}

	adminPool, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		return fmt.Errorf("connect to postgres admin database: %w", err)
	}
	defer adminPool.Close()

	var exists bool
	if err := adminPool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", targetName).Scan(&exists); err != nil {
		return fmt.Errorf("check database existence: %w", err)
	}
	if exists {
		slog.DebugContext(ctx, "database already exists", "database", targetName)
		return nil
	}

	createStmt := "CREATE DATABASE " + quoteIdentifier(targetName)
	if _, err := adminPool.Exec(ctx, createStmt); err != nil {
		return fmt.Errorf("create database %q: %w", targetName, err)
	}
	slog.InfoContext(ctx, "database created", "database", targetName)
	return nil
}

func NewRepository(ctx context.Context, databaseURL string) (*Repository, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	return &Repository{pool: pool}, nil
}

func (r *Repository) Init(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS records (
	id BIGSERIAL PRIMARY KEY,
	url TEXT NOT NULL,
	scraped_at TIMESTAMPTZ NOT NULL,
	extracted_data JSONB NOT NULL
);`
	if _, err := r.pool.Exec(ctx, query); err != nil {
		return fmt.Errorf("create records table: %w", err)
	}
	slog.DebugContext(ctx, "records table ensured")
	return nil
}

func (r *Repository) Save(ctx context.Context, record core.Record) error {
	payload, err := json.Marshal(record.ExtractedData)
	if err != nil {
		return fmt.Errorf("marshal extracted data: %w", err)
	}

	const query = `
INSERT INTO records (url, scraped_at, extracted_data)
VALUES ($1, $2, $3);`
	if _, err := r.pool.Exec(ctx, query, record.URL, record.ScrapedAt, payload); err != nil {
		return fmt.Errorf("insert record: %w", err)
	}
	slog.DebugContext(ctx, "record saved", "url", record.URL)
	return nil
}

func (r *Repository) Close() error {
	if r == nil || r.pool == nil {
		return nil
	}
	r.pool.Close()
	return nil
}

func deriveAdminConnection(databaseURL string) (targetName string, adminURL string, err error) {
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return "", "", fmt.Errorf("parse database url: %w", err)
	}

	targetName = strings.TrimPrefix(path.Clean(parsed.Path), "/")
	if targetName == "" || targetName == "." {
		return "", "", fmt.Errorf("database name is required in DATABASE_URL path")
	}

	parsed.Path = "/postgres"
	return targetName, parsed.String(), nil
}

func quoteIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}
