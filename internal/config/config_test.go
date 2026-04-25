package config

import "testing"

func TestResolveProvider(t *testing.T) {
	tests := []struct {
		name         string
		cfg          Config
		wantProvider string
		wantModel    string
		wantFallback bool
		wantErr      bool
	}{
		{
			name: "auto uses gemini when key exists",
			cfg: Config{
				LLMProvider:  "auto",
				GeminiAPIKey: "key",
				GeminiModel:  "models/gemini-3-flash-preview",
				OllamaModel:  "qwen2.5:7b",
			},
			wantProvider: "gemini",
			wantModel:    "models/gemini-3-flash-preview",
			wantFallback: true,
		},
		{
			name: "auto uses ollama when no gemini key",
			cfg: Config{
				LLMProvider: "auto",
				OllamaModel: "qwen2.5:7b",
			},
			wantProvider: "ollama",
			wantModel:    "qwen2.5:7b",
			wantFallback: false,
		},
		{
			name: "gemini forced",
			cfg: Config{
				LLMProvider: "gemini",
				GeminiModel: "models/gemini-3-flash-preview",
			},
			wantProvider: "gemini",
			wantModel:    "models/gemini-3-flash-preview",
			wantFallback: false,
		},
		{
			name: "gemini missing model returns error",
			cfg: Config{
				LLMProvider: "gemini",
			},
			wantErr: true,
		},
		{
			name: "invalid provider returns error",
			cfg: Config{
				LLMProvider: "bad-provider",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotProvider, gotModel, gotFallback, err := tt.cfg.ResolveProvider()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolveProvider returned error: %v", err)
			}
			if gotProvider != tt.wantProvider {
				t.Fatalf("provider mismatch: got %q want %q", gotProvider, tt.wantProvider)
			}
			if gotModel != tt.wantModel {
				t.Fatalf("model mismatch: got %q want %q", gotModel, tt.wantModel)
			}
			if gotFallback != tt.wantFallback {
				t.Fatalf("fallback mismatch: got %v want %v", gotFallback, tt.wantFallback)
			}
		})
	}
}

func TestLoadFromEnvDefaults(t *testing.T) {
	t.Setenv("GEMINI_MODEL", "")
	t.Setenv("OLLAMA_BASE_URL", "")
	t.Setenv("OLLAMA_MODEL", "")
	t.Setenv("LLM_PROVIDER", "")
	t.Setenv("MAX_URLS_PER_RUN", "")
	t.Setenv("API_ADDR", "")
	t.Setenv("API_REQUEST_TIMEOUT_SECONDS", "")

	cfg := LoadFromEnv()
	if cfg.GeminiModel != "" {
		t.Fatalf("unexpected default GeminiModel: %q", cfg.GeminiModel)
	}
	if cfg.OllamaBaseURL != "http://localhost:11434" {
		t.Fatalf("unexpected default OllamaBaseURL: %q", cfg.OllamaBaseURL)
	}
	if cfg.OllamaModel != "" {
		t.Fatalf("unexpected default OllamaModel: %q", cfg.OllamaModel)
	}
	if cfg.LLMProvider != "auto" {
		t.Fatalf("unexpected default LLMProvider: %q", cfg.LLMProvider)
	}
}
