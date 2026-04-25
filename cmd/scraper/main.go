package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go-scraper-ai/internal/app"
	"go-scraper-ai/internal/config"
	"go-scraper-ai/internal/logging"

	"github.com/joho/godotenv"
)

func main() {
	loadEnvFile()
	configureLogging()

	var (
		schemaPath = flag.String("schema", "", "Path to JSON schema file")
		workers    = flag.Int("workers", 4, "Number of concurrent workers")
		dbURL      = flag.String("db-url", "", "Postgres connection URL (fallback: DATABASE_URL)")
		prompt     = flag.String("prompt", "", "User request to plan scraping targets")
	)
	flag.Parse()
	cfg := config.LoadFromEnv()
	resolvedDBURL := resolveDBURL(*dbURL, cfg)
	llmProvider, llmModel, _, err := cfg.ResolveProvider()
	if err != nil {
		exitf("resolve provider: %v", err)
	}
	slog.Info("starting scraper pipeline", "workers", *workers, "provider", llmProvider, "model", llmModel)

	urls := flag.Args()
	if err := validateInputs(*schemaPath, *workers, resolvedDBURL, *prompt, urls); err != nil {
		exitf("input validation failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pipeline := app.NewPipeline(cfg)
	result, err := pipeline.Run(ctx, app.RunInput{
		Prompt:     *prompt,
		URLs:       urls,
		SchemaPath: *schemaPath,
		Workers:    *workers,
		DBURL:      resolvedDBURL,
	})
	if err != nil {
		exitf("pipeline failed: %v", err)
	}
	fmt.Println(result.Report)
	fmt.Printf("completed %d URL job(s)\n", len(result.URLs))
	slog.Info("pipeline finished", "jobs", len(result.URLs), "records", result.RecordsSaved)
}

func validateInputs(schemaPath string, workers int, dbURL, prompt string, urls []string) error {
	if schemaPath == "" {
		return fmt.Errorf("--schema is required")
	}
	if workers <= 0 {
		return fmt.Errorf("--workers must be greater than zero")
	}
	if dbURL == "" {
		return fmt.Errorf("--db-url is required")
	}
	if len(urls) == 0 && prompt == "" {
		return fmt.Errorf("provide URL args or --prompt")
	}
	return nil
}

func loadEnvFile() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		exitf("load .env file: %v", err)
	}
}

func configureLogging() {
	cfg := config.LoadFromEnv()
	level := cfg.LogLevel
	format := cfg.LogFormat
	if err := logging.ConfigureDefaultLogger(level, format); err != nil {
		exitf("configure logging: %v", err)
	}
}

func resolveDBURL(flagDBURL string, cfg config.Config) string {
	if flagDBURL != "" {
		return flagDBURL
	}
	return cfg.DatabaseURL
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
