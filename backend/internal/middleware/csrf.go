package middleware

import (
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
		// Only check state-changing methods
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "DELETE" || r.Method == "PATCH" {
			origin := r.Header.Get("Origin")
			referer := r.Header.Get("Referer")

			// Check Origin header first (preferred)
			if origin != "" {
				if !isAllowedOrigin(origin, allowedOrigin) {
					http.Error(w, "CSRF validation failed: invalid origin", http.StatusForbidden)
					return
				}
			} else if referer != "" {
				// Fall back to Referer header
				if !isAllowedReferer(referer, allowedOrigin) {
					http.Error(w, "CSRF validation failed: invalid referer", http.StatusForbidden)
					return
				}
			}
			// If both are empty, allow the request (could be same-origin or API client)
			// The SameSite cookie attribute provides additional protection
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
