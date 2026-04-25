package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	genai "google.golang.org/genai"

	"go-scraper-ai/internal/core"
)

func (e *ExtractorService) Extract(ctx context.Context, input core.ExtractionInput) (map[string]any, error) {
	if len(input.JSONSchema) == 0 {
		return nil, fmt.Errorf("json schema is required")
	}
	if e.provider == "gemini" {
		return e.extractWithGemini(ctx, input)
	}
	return e.extractWithOllama(ctx, input)
}

func (e *ExtractorService) extractWithGemini(ctx context.Context, input core.ExtractionInput) (map[string]any, error) {
	schema, err := parseRuntimeSchema(input.JSONSchema)
	if err != nil {
		return nil, err
	}

	prompt := buildExtractionPrompt(input)
	slog.DebugContext(ctx, "extractor calling gemini", "model", e.model, "url", input.URL)
	resp, err := generateGeminiWithRetry(ctx, "extract", func(ctx context.Context) (*genai.GenerateContentResponse, error) {
		return e.geminiClient.Models.GenerateContent(
			ctx,
			e.model,
			genai.Text(prompt),
			&genai.GenerateContentConfig{
				ResponseMIMEType: "application/json",
				ResponseSchema:   schema,
			},
		)
	})
	if err != nil {
		if isJSONModeUnsupportedError(err) {
			return e.extractWithGeminiTextJSON(ctx, input)
		}
		if e.ollamaClient != nil && isRateLimitOrQuotaError(err) {
			slog.WarnContext(ctx, "extractor falling back to ollama after gemini limit", "model", e.model, "url", input.URL)
			return e.extractWithOllama(ctx, input)
		}
		return nil, fmt.Errorf("generate extraction content: %w", err)
	}

	responseText, err := textFromResponse(resp)
	if err != nil {
		return nil, err
	}

	var extracted map[string]any
	if err := json.Unmarshal([]byte(responseText), &extracted); err != nil {
		return nil, fmt.Errorf("decode extraction json: %w", err)
	}
	slog.DebugContext(ctx, "extractor completed", "url", input.URL, "keys", len(extracted))
	return extracted, nil
}

func (e *ExtractorService) extractWithGeminiTextJSON(ctx context.Context, input core.ExtractionInput) (map[string]any, error) {
	prompt := buildExtractionPrompt(input) + "\nReturn only valid JSON object."
	slog.WarnContext(ctx, "extractor using gemini text-mode json fallback", "model", e.model, "url", input.URL)
	resp, err := generateGeminiWithRetry(ctx, "extract-text-json", func(ctx context.Context) (*genai.GenerateContentResponse, error) {
		return e.geminiClient.Models.GenerateContent(
			ctx,
			e.model,
			genai.Text(prompt),
			&genai.GenerateContentConfig{
				ResponseMIMEType: "text/plain",
			},
		)
	})
	if err != nil {
		return nil, fmt.Errorf("generate extraction content text fallback: %w", err)
	}
	text, err := textFromResponse(resp)
	if err != nil {
		return nil, err
	}
	jsonText, err := extractJSONObjectText(text)
	if err != nil {
		return nil, err
	}
	var extracted map[string]any
	if err := json.Unmarshal([]byte(jsonText), &extracted); err != nil {
		return nil, fmt.Errorf("decode extraction json text fallback: %w", err)
	}
	return extracted, nil
}

func (e *ExtractorService) extractWithOllama(ctx context.Context, input core.ExtractionInput) (map[string]any, error) {
	var schemaMap map[string]any
	if err := json.Unmarshal(input.JSONSchema, &schemaMap); err != nil {
		return nil, fmt.Errorf("invalid json schema: %w", err)
	}
	prompt := buildExtractionPrompt(input)
	slog.DebugContext(ctx, "extractor calling ollama", "model", e.model, "url", input.URL)
	text, err := e.ollamaClient.Generate(ctx, OllamaGenerateRequest{
		Model:  e.model,
		Prompt: prompt,
		Format: schemaMap,
	})
	if err != nil {
		return nil, fmt.Errorf("generate extraction content: %w", err)
	}

	var extracted map[string]any
	if err := json.Unmarshal([]byte(text), &extracted); err != nil {
		return nil, fmt.Errorf("decode extraction json: %w", err)
	}
	return extracted, nil
}

func buildExtractionPrompt(input core.ExtractionInput) string {
	source := strings.TrimSpace(input.Text)
	if source == "" {
		source = strings.TrimSpace(input.HTML)
	}
	maxChars := resolveMaxInputChars()
	if len(source) > maxChars {
		source = source[:maxChars]
	}
	return fmt.Sprintf(
		"Extract structured data from the page content.\nURL: %s\nReturn valid JSON that strictly matches the schema.\nContent:\n%s",
		input.URL,
		source,
	)
}

func resolveMaxInputChars() int {
	value := strings.TrimSpace(os.Getenv("MAX_INPUT_CHARS"))
	if value == "" {
		return 4000
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 4000
	}
	return n
}
