package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config contains runtime settings loaded from environment variables.
type Config struct {
	DatabaseURL string

	GeminiAPIKey string
	GeminiModel  string

	OllamaBaseURL string
	OllamaModel   string

	LLMProvider string

	MaxURLsPerRun int

	APIAddr             string
	APIRequestTimeout   time.Duration
	GeminiMinIntervalMS int
	GeminiRetryAttempts int
	MaxInputChars       int
	LogLevel            string
	LogFormat           string
}

// LoadFromEnv reads known environment variables into Config with defaults.
func LoadFromEnv() Config {
	cfg := Config{
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),

		GeminiAPIKey: strings.TrimSpace(os.Getenv("GEMINI_API_KEY")),
		GeminiModel:  strings.TrimSpace(os.Getenv("GEMINI_MODEL")),

		OllamaBaseURL: strings.TrimSpace(os.Getenv("OLLAMA_BASE_URL")),
		OllamaModel:   strings.TrimSpace(os.Getenv("OLLAMA_MODEL")),

		LLMProvider: strings.ToLower(strings.TrimSpace(os.Getenv("LLM_PROVIDER"))),

		MaxURLsPerRun: envInt("MAX_URLS_PER_RUN", 3),

		APIAddr:           strings.TrimSpace(os.Getenv("API_ADDR")),
		APIRequestTimeout: time.Duration(envInt("API_REQUEST_TIMEOUT_SECONDS", 120)) * time.Second,

		GeminiMinIntervalMS: envInt("GEMINI_MIN_INTERVAL_MS", 1200),
		GeminiRetryAttempts: envInt("GEMINI_RETRY_ATTEMPTS", 3),
		MaxInputChars:       envInt("MAX_INPUT_CHARS", 4000),
		LogLevel:            strings.TrimSpace(os.Getenv("LOG_LEVEL")),
		LogFormat:           strings.TrimSpace(os.Getenv("LOG_FORMAT")),
	}

	if cfg.GeminiModel != "" && !strings.HasPrefix(cfg.GeminiModel, "models/") {
		cfg.GeminiModel = "models/" + cfg.GeminiModel
	}

	if cfg.OllamaBaseURL == "" {
		cfg.OllamaBaseURL = "http://localhost:11434"
	}
	if cfg.APIAddr == "" {
		cfg.APIAddr = ":8080"
	}
	if cfg.LLMProvider == "" {
		cfg.LLMProvider = "auto"
	}
	if cfg.MaxURLsPerRun <= 0 {
		cfg.MaxURLsPerRun = 3
	}
	if cfg.APIRequestTimeout <= 0 {
		cfg.APIRequestTimeout = 120 * time.Second
	}
	return cfg
}

// ResolveProvider chooses active LLM provider/model based on config policy.
func (c Config) ResolveProvider() (provider, model string, ollamaFallback bool, err error) {
	switch c.LLMProvider {
	case "auto":
		if c.GeminiAPIKey != "" {
			if c.GeminiModel == "" {
				return "", "", false, fmt.Errorf("GEMINI_MODEL is required when GEMINI_API_KEY is set")
			}
			return "gemini", c.GeminiModel, true, nil
		}
		if c.OllamaModel == "" {
			return "", "", false, fmt.Errorf("OLLAMA_MODEL is required when using Ollama provider")
		}
		return "ollama", c.OllamaModel, false, nil
	case "gemini":
		if c.GeminiModel == "" {
			return "", "", false, fmt.Errorf("GEMINI_MODEL is required for LLM_PROVIDER=gemini")
		}
		return "gemini", c.GeminiModel, false, nil
	case "ollama":
		if c.OllamaModel == "" {
			return "", "", false, fmt.Errorf("OLLAMA_MODEL is required for LLM_PROVIDER=ollama")
		}
		return "ollama", c.OllamaModel, false, nil
	default:
		return "", "", false, fmt.Errorf("unsupported LLM_PROVIDER %q (use auto|gemini|ollama)", c.LLMProvider)
	}
}

func envInt(name string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return fallback
	}
	var out int
	if _, err := fmt.Sscanf(raw, "%d", &out); err != nil || out <= 0 {
		return fallback
	}
	return out
}
