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

func (f *ReportFormatterService) ToMarkdown(ctx context.Context, input core.ReportInput) (string, error) {
	if len(input.Records) == 0 {
		return "", fmt.Errorf("at least one record is required")
	}
	recordsJSON, err := json.Marshal(input.Records)
	if err != nil {
		return "", fmt.Errorf("marshal records: %w", err)
	}
	if f.provider == "gemini" {
		return f.markdownWithGemini(ctx, input, recordsJSON)
	}
	return f.markdownWithOllama(ctx, input, recordsJSON)
}

func (f *ReportFormatterService) markdownWithGemini(ctx context.Context, input core.ReportInput, recordsJSON []byte) (string, error) {
	prompt := fmt.Sprintf(
		"Create a concise markdown report from scraped structured records.\nUser prompt: %s\nSchema:\n%s\nRecords:\n%s",
		input.UserPrompt,
		string(input.SchemaJSON),
		string(recordsJSON),
	)
	slog.InfoContext(ctx, "formatter calling gemini", "model", f.model, "records", len(input.Records))
	resp, err := generateGeminiWithRetry(ctx, "format", func(ctx context.Context) (*genai.GenerateContentResponse, error) {
		return f.geminiClient.Models.GenerateContent(
			ctx,
			f.model,
			genai.Text(prompt),
			&genai.GenerateContentConfig{
				ResponseMIMEType: "text/plain",
			},
		)
	})
	if err != nil {
		if f.ollamaClient != nil && isRateLimitOrQuotaError(err) {
			slog.WarnContext(ctx, "formatter falling back to ollama after gemini limit", "model", f.model)
			return f.markdownWithOllama(ctx, input, recordsJSON)
		}
		return "", fmt.Errorf("generate markdown content: %w", err)
	}
	return formatTextFromResponse(resp)
}

func (f *ReportFormatterService) markdownWithOllama(ctx context.Context, input core.ReportInput, recordsJSON []byte) (string, error) {
	prompt := fmt.Sprintf(
		"Create a concise markdown report from scraped structured records.\nUser prompt: %s\nSchema:\n%s\nRecords:\n%s",
		input.UserPrompt,
		string(input.SchemaJSON),
		string(recordsJSON),
	)
	slog.InfoContext(ctx, "formatter calling ollama", "model", f.model, "records", len(input.Records))
	return f.ollamaClient.Generate(ctx, OllamaGenerateRequest{
		Model:  f.model,
		Prompt: prompt,
	})
}

func formatTextFromResponse(resp *genai.GenerateContentResponse) (string, error) {
	if resp == nil {
		return "", fmt.Errorf("gemini returned no candidates")
	}
	out := strings.TrimSpace(resp.Text())
	if out == "" {
		return "", fmt.Errorf("gemini returned empty text")
	}
	return out, nil
}
