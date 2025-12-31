package logger

import (
	"context"
	"log/slog"
	"os"
)

type CtxKey string

const (
	RequestIDKey CtxKey = "request_id"
	UserIDKey    CtxKey = "user_id"
	TraceIDKey   CtxKey = "trace_id"
)

// Setup initializes the global logger based on the environment
func Setup(env string) {
	var handler slog.Handler

	opts := &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug, // Default to Debug for flexibility
	}

	if env == "production" {
		opts.Level = slog.LevelInfo
		// JSON Handler for structured logs in production (Loki compatible)
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		// Text Handler for development
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	// Wrap with CheckHandler to extract context values
	logger := slog.New(&ContextHandler{Handler: handler})
	slog.SetDefault(logger)
}

// ContextHandler wraps slog.Handler to add context values
type ContextHandler struct {
	slog.Handler
}

// Handle adds context values to the record
func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if reqID, ok := ctx.Value(RequestIDKey).(string); ok {
		r.AddAttrs(slog.String("request_id", reqID))
	}
	if userID, ok := ctx.Value(UserIDKey).(string); ok {
		r.AddAttrs(slog.String("user_id", userID))
	}
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok {
		r.AddAttrs(slog.String("trace_id", traceID))
	}

	return h.Handler.Handle(ctx, r)
}

// Error logs an error with a specific key and adds source info
func Error(ctx context.Context, msg string, err error, attrs ...slog.Attr) {
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	// Caller info is handled by AddSource in HandlerOptions, but we can be explicit if needed
	// For now rely on standard source attribution
	slog.LogAttrs(ctx, slog.LevelError, msg, attrs...)
}
