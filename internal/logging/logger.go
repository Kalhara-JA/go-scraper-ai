package logging

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

// ConfigureDefaultLogger sets the process-wide slog default logger.
func ConfigureDefaultLogger(levelText, formatText string) error {
	level, err := parseLevel(levelText)
	if err != nil {
		return err
	}

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: false,
	}

	var handler slog.Handler
	switch strings.ToLower(strings.TrimSpace(formatText)) {
	case "", "text":
		handler = slog.NewTextHandler(os.Stderr, opts)
	case "json":
		handler = slog.NewJSONHandler(os.Stderr, opts)
	default:
		return fmt.Errorf("unsupported LOG_FORMAT %q (use text or json)", formatText)
	}

	slog.SetDefault(slog.New(handler))
	return nil
}

func parseLevel(levelText string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(levelText)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("unsupported LOG_LEVEL %q (use debug|info|warn|error)", levelText)
	}
}
