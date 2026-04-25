package ai

import (
	"context"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	genai "google.golang.org/genai"
)

var (
	geminiLimiterMu      sync.Mutex
	lastGeminiRequestUTC time.Time
)

func generateGeminiWithRetry(ctx context.Context, operation string, fn func(context.Context) (*genai.GenerateContentResponse, error)) (*genai.GenerateContentResponse, error) {
	maxAttempts := resolveGeminiRetryAttempts()
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := waitForGeminiRateLimit(ctx); err != nil {
			return nil, err
		}
		resp, err := fn(ctx)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !isRetryableGeminiError(err) || attempt == maxAttempts {
			break
		}
		backoff := time.Duration(1<<uint(attempt-1)) * time.Second
		if backoff > 8*time.Second {
			backoff = 8 * time.Second
		}
		slog.WarnContext(ctx, "gemini request retrying", "operation", operation, "attempt", attempt, "max_attempts", maxAttempts, "backoff", backoff, "error", err)
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, lastErr
}

func waitForGeminiRateLimit(ctx context.Context) error {
	minInterval := resolveGeminiMinInterval()
	if minInterval <= 0 {
		return nil
	}

	geminiLimiterMu.Lock()
	wait := minInterval - time.Since(lastGeminiRequestUTC)
	if wait < 0 {
		wait = 0
	}
	target := time.Now().Add(wait)
	geminiLimiterMu.Unlock()

	if wait > 0 {
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	geminiLimiterMu.Lock()
	if time.Now().After(target) {
		lastGeminiRequestUTC = time.Now()
	} else {
		lastGeminiRequestUTC = target
	}
	geminiLimiterMu.Unlock()
	return nil
}

func isRetryableGeminiError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "quota") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "too many requests") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "temporarily unavailable") ||
		strings.Contains(msg, "internal")
}

func isRateLimitOrQuotaError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "quota") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "too many requests")
}

func resolveGeminiRetryAttempts() int {
	value := strings.TrimSpace(os.Getenv("GEMINI_RETRY_ATTEMPTS"))
	if value == "" {
		return 3
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 3
	}
	return n
}

func resolveGeminiMinInterval() time.Duration {
	value := strings.TrimSpace(os.Getenv("GEMINI_MIN_INTERVAL_MS"))
	if value == "" {
		return 1200 * time.Millisecond
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return 1200 * time.Millisecond
	}
	return time.Duration(n) * time.Millisecond
}
