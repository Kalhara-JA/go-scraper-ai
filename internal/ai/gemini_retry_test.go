package ai

import (
	"context"
	"errors"
	"testing"

	genai "google.golang.org/genai"
)

func TestRetryClassification(t *testing.T) {
	if !isRetryableGeminiError(errors.New("429 too many requests")) {
		t.Fatalf("expected 429 to be retryable")
	}
	if isRetryableGeminiError(errors.New("validation failed")) {
		t.Fatalf("expected validation error to be non-retryable")
	}
	if !isRateLimitOrQuotaError(errors.New("quota exceeded")) {
		t.Fatalf("expected quota error to be classified as rate-limit/quota")
	}
}

func TestGenerateGeminiWithRetry_Success(t *testing.T) {
	t.Setenv("GEMINI_MIN_INTERVAL_MS", "0")
	t.Setenv("GEMINI_RETRY_ATTEMPTS", "3")

	callCount := 0
	resp, err := generateGeminiWithRetry(context.Background(), "test", func(context.Context) (*genai.GenerateContentResponse, error) {
		callCount++
		return &genai.GenerateContentResponse{}, nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil {
		t.Fatalf("expected non-nil response")
	}
	if callCount != 1 {
		t.Fatalf("expected single attempt, got %d", callCount)
	}
}
