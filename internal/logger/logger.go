package logger

import (
	"context"
	"log/slog"
	"os"
)

// contextKey is unexported to avoid collisions
type contextKey string

const loggerKey contextKey = "logger"

// New creates a structured JSON logger.
// In production use JSON; in development use text for readability.
func New(env string) *slog.Logger {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true, // includes file:line in every log entry
	}

	if env == "production" {
		// JSON — easy to ship to Datadog, Loki, CloudWatch, etc.
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		// Human-readable text for local development
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

// WithContext stores the logger inside the context so any layer
// (handler → usecase → worker) can retrieve it without passing
// *slog.Logger through every function signature.
func WithContext(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, l)
}

// FromContext retrieves the logger from context.
// Falls back to a default stdout logger so callers never get nil.
func FromContext(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(loggerKey).(*slog.Logger); ok && l != nil {
		return l
	}
	return slog.Default()
}

// WithFields returns a child logger pre-loaded with key-value pairs.
func WithFields(l *slog.Logger, args ...any) *slog.Logger {
	return l.With(args...)
}
