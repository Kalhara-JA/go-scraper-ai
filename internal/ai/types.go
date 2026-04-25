package ai

import (
	"strings"

	genai "google.golang.org/genai"
)

// ExtractorService implements schema-based extraction using Gemini or Ollama.
type ExtractorService struct {
	geminiClient *genai.Client
	ollamaClient *OllamaClient
	model        string
	provider     string
}

// PlannerService creates scrape plans from user prompts.
type PlannerService struct {
	geminiClient *genai.Client
	ollamaClient *OllamaClient
	model        string
	provider     string
}

// ReportFormatterService formats structured records into markdown.
type ReportFormatterService struct {
	geminiClient *genai.Client
	ollamaClient *OllamaClient
	model        string
	provider     string
}

// NewExtractorService constructs an extractor for configured provider.
func NewExtractorService(client *genai.Client, model string, ollamaBaseURL string) *ExtractorService {
	extractor := &ExtractorService{}
	if strings.TrimSpace(ollamaBaseURL) != "" {
		extractor.ollamaClient = NewOllamaClient(ollamaBaseURL)
	}
	if client != nil {
		extractor.geminiClient = client
		extractor.model = normalizeGeminiModel(model)
		extractor.provider = "gemini"
		return extractor
	}
	if extractor.ollamaClient == nil {
		extractor.ollamaClient = NewOllamaClient(ollamaBaseURL)
	}
	extractor.model = model
	extractor.provider = "ollama"
	return extractor
}

// NewPlannerService constructs a planner for configured provider.
func NewPlannerService(client *genai.Client, model string, ollamaBaseURL string) *PlannerService {
	planner := &PlannerService{}
	if strings.TrimSpace(ollamaBaseURL) != "" {
		planner.ollamaClient = NewOllamaClient(ollamaBaseURL)
	}
	if client != nil {
		planner.geminiClient = client
		planner.model = normalizeGeminiModel(model)
		planner.provider = "gemini"
		return planner
	}
	if planner.ollamaClient == nil {
		planner.ollamaClient = NewOllamaClient(ollamaBaseURL)
	}
	planner.model = model
	planner.provider = "ollama"
	return planner
}

// NewReportFormatterService constructs a markdown formatter for configured provider.
func NewReportFormatterService(client *genai.Client, model string, ollamaBaseURL string) *ReportFormatterService {
	formatter := &ReportFormatterService{}
	if strings.TrimSpace(ollamaBaseURL) != "" {
		formatter.ollamaClient = NewOllamaClient(ollamaBaseURL)
	}
	if client != nil {
		formatter.geminiClient = client
		formatter.model = normalizeGeminiModel(model)
		formatter.provider = "gemini"
		return formatter
	}
	if formatter.ollamaClient == nil {
		formatter.ollamaClient = NewOllamaClient(ollamaBaseURL)
	}
	formatter.model = model
	formatter.provider = "ollama"
	return formatter
}

func normalizeGeminiModel(model string) string {
	model = strings.TrimSpace(model)
	if model == "" {
		return ""
	}
	if !strings.HasPrefix(model, "models/") {
		model = "models/" + model
	}
	return model
}
