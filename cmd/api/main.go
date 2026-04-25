package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	internalapi "go-scraper-ai/internal/api"
	"go-scraper-ai/internal/config"
	"go-scraper-ai/internal/logging"
)

func main() {
	loadEnvFile()
	configureLogging()

	mux := internalapi.NewMux()

	addr := resolveListenAddr()
	slog.Info("api server starting", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("api server failed", "error", err)
		os.Exit(1)
	}
}

func resolveListenAddr() string {
	cfg := config.LoadFromEnv()
	addr := cfg.APIAddr
	if addr == "" {
		return ":8080"
	}
	return addr
}

func loadEnvFile() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Warn("failed loading .env", "error", err)
	}
}

func configureLogging() {
	cfg := config.LoadFromEnv()
	level := cfg.LogLevel
	format := cfg.LogFormat
	if err := logging.ConfigureDefaultLogger(level, format); err != nil {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
		slog.Warn("failed configuring logger; using default", "error", err)
	}
}
