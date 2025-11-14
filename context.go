package slogr

import (
	"context"
	"log/slog"
)

// ContextKey is a type used for context keys to avoid collisions
type ContextKey string

const (
	// LoggerKey is the context key for storing the logger
	LoggerKey ContextKey = "slogr_logger"
	// AttrsKey is the context key for storing attributes
	AttrsKey ContextKey = "slogr_attrs"
)

// WithLogger returns a new context with the logger added
func WithLogger(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, LoggerKey, logger)
}

// FromContext extracts a logger from the context
// Returns nil if no logger is found
func FromContext(ctx context.Context) *Logger {
	if logger, ok := ctx.Value(LoggerKey).(*Logger); ok {
		return logger
	}
	return nil
}

// WithAttrs returns a new context with attributes added
func WithAttrs(ctx context.Context, attrs ...slog.Attr) context.Context {
	existing := getAttrs(ctx)
	existing = append(existing, attrs...)
	return context.WithValue(ctx, AttrsKey, existing)
}

// getAttrs extracts attributes from context
func getAttrs(ctx context.Context) []slog.Attr {
	if attrs, ok := ctx.Value(AttrsKey).([]slog.Attr); ok {
		return attrs
	}
	return []slog.Attr{}
}
