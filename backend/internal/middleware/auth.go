// middleware/auth.go
package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"resume-matcher/internal/auth"
	"strings"

	"github.com/google/uuid"
)

// Key type for context values
type contextKey string

const (
	// UserIDKey is the key for user ID in the request context
	UserIDKey contextKey = "userID"
)

// AuthMiddleware checks JWT tokens and adds user info to the request context
func AuthMiddleware(authService auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			clientIP := getClientIP(r)

			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				slog.WarnContext(r.Context(), "auth_missing_header",
					slog.String("path", r.URL.Path),
					slog.String("client_ip", clientIP),
				)
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			// Check Bearer token format
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				slog.WarnContext(r.Context(), "auth_invalid_format",
					slog.String("path", r.URL.Path),
					slog.String("client_ip", clientIP),
				)
				http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
				return
			}

			tokenString := parts[1]

			// Validate the token
			claims, err := authService.ValidateToken(tokenString)
			if err != nil {
				slog.WarnContext(r.Context(), "auth_invalid_token",
					slog.String("path", r.URL.Path),
					slog.String("client_ip", clientIP),
					slog.String("error", err.Error()),
				)
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			// Extract user ID from claims
			userIDStr, ok := claims["sub"].(string)
			if !ok {
				slog.WarnContext(r.Context(), "auth_invalid_claims",
					slog.String("path", r.URL.Path),
					slog.String("client_ip", clientIP),
				)
				http.Error(w, "Invalid token claims", http.StatusUnauthorized)
				return
			}

			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				slog.WarnContext(r.Context(), "auth_invalid_user_id",
					slog.String("path", r.URL.Path),
					slog.String("client_ip", clientIP),
				)
				http.Error(w, "Invalid user ID in token", http.StatusUnauthorized)
				return
			}

			// Add user ID to request context
			ctx := context.WithValue(r.Context(), UserIDKey, userID)

			// Call the next handler with the enhanced context
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID retrieves the user ID from the request context
func GetUserID(r *http.Request) (uuid.UUID, bool) {
	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)

	return userID, ok
}
