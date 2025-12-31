package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"resume-matcher/internal/logger"

	"github.com/google/uuid"
)

type responseWriter struct {
	http.ResponseWriter
	status int
	writes bool
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.writes = true
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.writes {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Generate RequestID if not present
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.New().String()
		}

		// Add RequestID to context
		ctx := context.WithValue(r.Context(), logger.RequestIDKey, reqID)
		w.Header().Set("X-Request-ID", reqID)

		// Wrap ResponseWriter to capture status
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rw, r.WithContext(ctx))

		duration := time.Since(start)

		// Log the request
		slog.LogAttrs(ctx, slog.LevelInfo, "http_request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", rw.status),
			slog.Duration("latency", duration),
			slog.String("client_ip", r.RemoteAddr),
			slog.String("user_agent", r.UserAgent()),
		)
	})
}
