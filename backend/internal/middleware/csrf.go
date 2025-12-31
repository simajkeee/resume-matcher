package middleware

import (
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// CSRFProtection validates Origin/Referer headers for state-changing requests
// This protects against CSRF attacks by ensuring requests come from allowed origins
func CSRFProtection(next http.Handler) http.Handler {
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	// Parse the allowed origin
	allowedOrigin, err := url.Parse(frontendURL)
	if err != nil {
		allowedOrigin = &url.URL{Scheme: "http", Host: "localhost:3000"}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip CSRF for webhook endpoints (they use signature verification instead)
		if strings.HasPrefix(r.URL.Path, "/api/webhooks/") {
			next.ServeHTTP(w, r)
			return
		}

		// Only check state-changing methods
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "DELETE" || r.Method == "PATCH" {
			origin := r.Header.Get("Origin")
			referer := r.Header.Get("Referer")
			clientIP := getClientIP(r)

			// Check Origin header first (preferred)
			if origin != "" {
				if !isAllowedOrigin(origin, allowedOrigin) {
					slog.WarnContext(r.Context(), "csrf_invalid_origin",
						slog.String("origin", origin),
						slog.String("expected", allowedOrigin.String()),
						slog.String("path", r.URL.Path),
						slog.String("client_ip", clientIP),
					)
					http.Error(w, "CSRF validation failed: invalid origin", http.StatusForbidden)
					return
				}
			} else if referer != "" {
				// Fall back to Referer header
				if !isAllowedReferer(referer, allowedOrigin) {
					slog.WarnContext(r.Context(), "csrf_invalid_referer",
						slog.String("referer", referer),
						slog.String("expected", allowedOrigin.String()),
						slog.String("path", r.URL.Path),
						slog.String("client_ip", clientIP),
					)
					http.Error(w, "CSRF validation failed: invalid referer", http.StatusForbidden)
					return
				}
			} else {
				// Both Origin and Referer are empty - reject for security
				// This prevents CSRF attacks where headers can be stripped
				slog.WarnContext(r.Context(), "csrf_missing_headers",
					slog.String("path", r.URL.Path),
					slog.String("client_ip", clientIP),
				)
				http.Error(w, "CSRF validation failed: missing origin and referer headers", http.StatusForbidden)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func isAllowedOrigin(origin string, allowed *url.URL) bool {
	parsed, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Host, allowed.Host)
}

func isAllowedReferer(referer string, allowed *url.URL) bool {
	parsed, err := url.Parse(referer)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Host, allowed.Host)
}
