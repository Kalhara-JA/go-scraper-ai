# Go Scraper AI

Generalized concurrent web scraper and AI data-structuring pipeline in Go.

This is a testing/learning repository built to practice Go language fundamentals, project structure, concurrency patterns, and API integration.

This project:
- accepts a runtime JSON schema (`--schema`)
- scrapes URLs concurrently
- extracts structured JSON into `map[string]any`
- stores results in PostgreSQL (`JSONB`)
- produces a final Markdown report
- supports Gemini and Ollama with fallback controls for quota-limited testing

## Quickstart (3 minutes)

```bash
git clone <your-repo-url>
cd go-scraper-ai
cp .env.example .env
go mod tidy
go run ./cmd/api
```

Then test:

```bash
curl -s http://localhost:8080/healthz
```

And run one scrape:

```bash
curl -s -X POST http://localhost:8080/v1/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "latest golang concurrency best practices",
    "workers": 2,
    "schema_path": "./schema.json"
  }'
```

## Tech Stack

- Go 1.24+
- `github.com/PuerkitoBio/goquery` (HTML parsing)
- `google.golang.org/genai` (official Gemini SDK)
- Ollama local API (`/api/generate`)
- `github.com/jackc/pgx/v5` (PostgreSQL)

## Project Structure

```text
cmd/scraper/           # CLI entrypoint
internal/core/         # shared interfaces and types
internal/worker/       # scraper + worker pool
internal/ai/           # Gemini/Ollama planner, extractor, formatter
internal/db/           # PostgreSQL repository and DB bootstrap
internal/logging/      # slog logger setup
schema.json            # sample runtime schema
```

## Architecture

```mermaid
flowchart LR
  cliInput[CLIInputs] --> schemaLoad[LoadSchema]
  cliInput --> providerSelect[SelectProvider]
  providerSelect --> plannerStep[PlannerPromptToURLs]
  plannerStep --> urlJobs[URLJobs]
  schemaLoad --> workerPool[WorkerPool]
  urlJobs --> workerPool
  workerPool --> scrapeStep[ScrapeHTMLText]
  scrapeStep --> extractStep[ExtractStructuredJSON]
  extractStep --> dbStep[SavePostgresJSONB]
  dbStep --> reportStep[FormatMarkdownReport]
  reportStep --> outputStep[PrintMarkdown]
```

## Provider Behavior

```mermaid
flowchart TD
  providerMode[LLM_PROVIDER] --> autoMode[auto]
  providerMode --> geminiMode[gemini]
  providerMode --> ollamaMode[ollama]
  autoMode --> hasKey{GEMINI_API_KEYSet}
  hasKey -->|yes| geminiPath[UseGemini]
  hasKey -->|no| ollamaPath[UseOllama]
  geminiPath --> limitHit{QuotaOrRateLimit}
  limitHit -->|yes| fallbackPath[FallbackToOllama]
  limitHit -->|no| donePath[ContinueGemini]
  geminiMode --> strictGemini[GeminiOnlyNoFallback]
  ollamaMode --> strictOllama[OllamaOnly]
```

## Prerequisites

- Go installed (`go version`)
- PostgreSQL running
- Optional for Gemini: API key from Google AI Studio
- Optional for Ollama: Ollama installed and model pulled

## Setup

1. Clone and enter project:

```bash
git clone <your-repo-url>
cd go-scraper-ai
```

2. Install dependencies:

```bash
go mod tidy
```

3. Configure environment:

```bash
cp .env.example .env
```

4. Edit `.env` values (database, provider, model).

## Environment Variables

From `.env.example`:

- `DATABASE_URL`: PostgreSQL DSN
- `GEMINI_API_KEY`: Gemini key (optional; commented by default)
- `GEMINI_MODEL`: Gemini model (for Gemini mode)
- `OLLAMA_BASE_URL`: Ollama endpoint (default `http://localhost:11434`)
- `OLLAMA_MODEL`: Ollama model tag (required when Ollama is used)
- `LLM_PROVIDER`: `auto | gemini | ollama`
- `MAX_URLS_PER_RUN`: safety cap for URL batch size
- `MAX_INPUT_CHARS`: max content chars sent for extraction
- `GEMINI_MIN_INTERVAL_MS`: minimum gap between Gemini requests
- `GEMINI_RETRY_ATTEMPTS`: retry attempts for transient Gemini errors
- `LOG_LEVEL`: `debug | info | warn | error`
- `LOG_FORMAT`: `text | json`

## Running

### 1) Prompt-driven mode (planner chooses URLs)

```bash
go run ./cmd/scraper \
  --schema ./schema.json \
  --prompt "latest golang concurrency best practices"
```

### 2) Explicit URL mode

```bash
go run ./cmd/scraper \
  --schema ./schema.json \
  --workers 2 \
  https://go.dev/doc/effective_go \
  https://pkg.go.dev/sync
```

### 3) Override DB URL at runtime

```bash
go run ./cmd/scraper \
  --schema ./schema.json \
  --db-url "postgres://postgres:postgres@localhost:5432/go_scraper_ai?sslmode=disable" \
  --prompt "golang memory model overview"
```

## API Mode

Start API server:

```bash
go run ./cmd/api
```

Health check:

```bash
curl -s http://localhost:8080/healthz
```

Scrape request with inline schema:

```bash
curl -s -X POST http://localhost:8080/v1/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "latest golang concurrency best practices",
    "workers": 2,
    "schema": {
      "type": "object",
      "properties": {
        "title": {"type": "string"},
        "summary": {"type": "string"},
        "key_points": {"type": "array", "items": {"type": "string"}}
      },
      "required": ["title", "summary"]
    }
  }'
```

Scrape request with explicit URLs and schema path:

```bash
curl -s -X POST http://localhost:8080/v1/scrape \
  -H "Content-Type: application/json" \
  -d '{
    "urls": ["https://go.dev/doc/effective_go", "https://pkg.go.dev/sync"],
    "schema_path": "./schema.json",
    "workers": 2
  }'
```

`/v1/scrape` response includes provider/model used, saved record count, `failed_count`, `failed_urls`, selected URLs, markdown report, and record payloads.

## Ollama Quick Start

If running local-only:

```bash
ollama pull gemma3:4b
```

In `.env`:

```env
LLM_PROVIDER=ollama
OLLAMA_MODEL=gemma3:4b
```

Then run the app normally.

## Gemini Quick Start

In `.env`:

```env
GEMINI_API_KEY=your_key
LLM_PROVIDER=gemini
GEMINI_MODEL=models/gemma-3-4b-it
```

Then run.

For testing with quotas, prefer:
- `LLM_PROVIDER=auto`
- low `MAX_URLS_PER_RUN`
- low `--workers` (for example `1`)

## Database Notes

- Database is auto-created if missing.
- Table is auto-created if missing:
  - `records(id, url, scraped_at, extracted_data)`
- `extracted_data` is stored as `JSONB`.

## Logging

Structured logging uses Go `log/slog`.

- text logs:
  - `LOG_FORMAT=text`
- JSON logs:
  - `LOG_FORMAT=json`

Use `LOG_LEVEL=debug` for deeper tracing during development.

## Sample Schema

`schema.json` is a starter schema. You can replace it with any JSON schema for your own extraction targets without changing Go structs.

## Build

```bash
go build ./...
```

## Developer Commands

```bash
make tidy
make build
make test
make run-cli
make run-api
```

## CI

GitHub Actions workflow is available at `.github/workflows/ci.yml` and runs:
- `go mod tidy` drift check
- `go build ./...`
- `go test ./...`

## Current Scope

This project is focused on developer/testing workflow and resilience under model limits:
- dynamic schema extraction
- multi-provider AI backend
- concurrency + persistence
- structured logging and fallback controls
