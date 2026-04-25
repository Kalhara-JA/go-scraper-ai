package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	genai "google.golang.org/genai"

	"go-scraper-ai/internal/core"
)

func (p *PlannerService) Plan(ctx context.Context, prompt string) (core.ScrapePlan, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return core.ScrapePlan{}, fmt.Errorf("prompt is required")
	}
	if p.provider == "gemini" {
		return p.planWithGemini(ctx, prompt)
	}
	return p.planWithOllama(ctx, prompt)
}

func (p *PlannerService) planWithGemini(ctx context.Context, prompt string) (core.ScrapePlan, error) {
	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"target_urls": {
				Type:  genai.TypeArray,
				Items: &genai.Schema{Type: genai.TypeString},
			},
			"search_hints": {
				Type:  genai.TypeArray,
				Items: &genai.Schema{Type: genai.TypeString},
			},
			"notes": {Type: genai.TypeString},
		},
		Required: []string{"target_urls"},
	}

	instruction := fmt.Sprintf("Create a practical scraping plan for: %s", prompt)
	slog.InfoContext(ctx, "planner calling gemini", "model", p.model)
	resp, err := generateGeminiWithRetry(ctx, "plan", func(ctx context.Context) (*genai.GenerateContentResponse, error) {
		return p.geminiClient.Models.GenerateContent(
			ctx,
			p.model,
			genai.Text(instruction),
			&genai.GenerateContentConfig{
				ResponseMIMEType: "application/json",
				ResponseSchema:   schema,
			},
		)
	})
	if err != nil {
		if isJSONModeUnsupportedError(err) {
			return p.planWithGeminiTextJSON(ctx, prompt)
		}
		if p.ollamaClient != nil && isRateLimitOrQuotaError(err) {
			slog.WarnContext(ctx, "planner falling back to ollama after gemini limit", "model", p.model)
			return p.planWithOllama(ctx, prompt)
		}
		return core.ScrapePlan{}, fmt.Errorf("generate planner content: %w", err)
	}
	responseText, err := textFromResponse(resp)
	if err != nil {
		return core.ScrapePlan{}, err
	}

	var out struct {
		TargetURLs  []string `json:"target_urls"`
		SearchHints []string `json:"search_hints"`
		Notes       string   `json:"notes"`
	}
	if err := json.Unmarshal([]byte(responseText), &out); err != nil {
		return core.ScrapePlan{}, fmt.Errorf("decode planner json: %w", err)
	}

	return core.ScrapePlan{
		UserPrompt:  prompt,
		TargetURLs:  out.TargetURLs,
		SearchHints: out.SearchHints,
		Notes:       out.Notes,
	}, nil
}

func (p *PlannerService) planWithGeminiTextJSON(ctx context.Context, prompt string) (core.ScrapePlan, error) {
	instruction := fmt.Sprintf(
		"Create a practical scraping plan for: %s\nReturn only a JSON object with keys: target_urls (string array), search_hints (string array), notes (string).",
		prompt,
	)
	slog.WarnContext(ctx, "planner using gemini text-mode json fallback", "model", p.model)
	resp, err := generateGeminiWithRetry(ctx, "plan-text-json", func(ctx context.Context) (*genai.GenerateContentResponse, error) {
		return p.geminiClient.Models.GenerateContent(
			ctx,
			p.model,
			genai.Text(instruction),
			&genai.GenerateContentConfig{
				ResponseMIMEType: "text/plain",
			},
		)
	})
	if err != nil {
		return core.ScrapePlan{}, fmt.Errorf("generate planner content text fallback: %w", err)
	}
	text, err := textFromResponse(resp)
	if err != nil {
		return core.ScrapePlan{}, err
	}
	jsonText, err := extractJSONObjectText(text)
	if err != nil {
		return core.ScrapePlan{}, err
	}
	var out struct {
		TargetURLs  []string `json:"target_urls"`
		SearchHints []string `json:"search_hints"`
		Notes       string   `json:"notes"`
	}
	if err := json.Unmarshal([]byte(jsonText), &out); err != nil {
		return core.ScrapePlan{}, fmt.Errorf("decode planner json text fallback: %w", err)
	}
	return core.ScrapePlan{
		UserPrompt:  prompt,
		TargetURLs:  out.TargetURLs,
		SearchHints: out.SearchHints,
		Notes:       out.Notes,
	}, nil
}

func (p *PlannerService) planWithOllama(ctx context.Context, prompt string) (core.ScrapePlan, error) {
	schemaMap := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"target_urls": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
			"search_hints": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
			"notes": map[string]any{"type": "string"},
		},
		"required": []string{"target_urls"},
	}
	instruction := fmt.Sprintf("Create a practical scraping plan for: %s", prompt)
	slog.InfoContext(ctx, "planner calling ollama", "model", p.model)
	text, err := p.ollamaClient.Generate(ctx, OllamaGenerateRequest{
		Model:  p.model,
		Prompt: instruction,
		Format: schemaMap,
	})
	if err != nil {
		return core.ScrapePlan{}, fmt.Errorf("generate planner content: %w", err)
	}
	var out struct {
		TargetURLs  []string `json:"target_urls"`
		SearchHints []string `json:"search_hints"`
		Notes       string   `json:"notes"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return core.ScrapePlan{}, fmt.Errorf("decode planner json: %w", err)
	}
	return core.ScrapePlan{
		UserPrompt:  prompt,
		TargetURLs:  out.TargetURLs,
		SearchHints: out.SearchHints,
		Notes:       out.Notes,
	}, nil
}
