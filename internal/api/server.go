package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"go-scraper-ai/internal/app"
	"go-scraper-ai/internal/config"
	"go-scraper-ai/internal/core"
	"go-scraper-ai/internal/worker"
)

type scrapeRequest struct {
	Prompt     string          `json:"prompt"`
	URLs       []string        `json:"urls"`
	Schema     json.RawMessage `json:"schema"`
	SchemaPath string          `json:"schema_path"`
	Workers    int             `json:"workers"`
	DBURL      string          `json:"db_url"`
}

type scrapeResponse struct {
	Provider     string        `json:"provider"`
	Model        string        `json:"model"`
	URLs         []string      `json:"urls"`
	RecordsSaved int           `json:"records_saved"`
	FailedCount  int           `json:"failed_count"`
	FailedURLs   []string      `json:"failed_urls"`
	DurationMS   int64         `json:"duration_ms"`
	Report       string        `json:"report"`
	Records      []core.Record `json:"records"`
}

// NewMux returns an HTTP mux with API routes registered.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", healthHandler)
	mux.HandleFunc("/v1/scrape", scrapeHandler)
	return mux
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":   true,
		"time": time.Now().UTC(),
	})
}

func scrapeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req scrapeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid json body: %v", err))
		return
	}

	cfg := config.LoadFromEnv()
	pipeline := app.NewPipeline(cfg)
	runCtx, cancel := context.WithTimeout(r.Context(), cfg.APIRequestTimeout)
	defer cancel()

	start := time.Now()
	result, err := pipeline.Run(runCtx, app.RunInput{
		Prompt:     req.Prompt,
		URLs:       req.URLs,
		SchemaJSON: app.ToJSONSchema(req.Schema),
		SchemaPath: req.SchemaPath,
		Workers:    req.Workers,
		DBURL:      req.DBURL,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, &scrapeResponse{
		Provider:     result.Provider,
		Model:        result.Model,
		URLs:         result.URLs,
		RecordsSaved: result.RecordsSaved,
		FailedCount:  len(result.FailedJobs),
		FailedURLs:   failedURLs(result.FailedJobs),
		DurationMS:   time.Since(start).Milliseconds(),
		Report:       result.Report,
		Records:      result.Records,
	})
}

func failedURLs(failed []worker.FailedJob) []string {
	if len(failed) == 0 {
		return nil
	}
	out := make([]string, 0, len(failed))
	for _, f := range failed {
		out = append(out, f.URL)
	}
	return out
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"error": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("write json response failed", "error", err)
	}
}
