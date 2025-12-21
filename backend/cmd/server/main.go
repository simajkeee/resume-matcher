package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"resume-matcher/internal/auth"
	"resume-matcher/internal/database"
	"resume-matcher/internal/handlers"
	"resume-matcher/internal/middleware"
	"resume-matcher/internal/models"
)

// custom ResponseWriter to capture status code
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func main() {
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:3000"
	}

	// Simple CORS middleware
	enableCORS := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", frontendURL)
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")

			if r.Method == "OPTIONS" {
				return
			}

			next(w, r)
		}
	}

	// Connect to Database
	database.ConnectDB()

	// Initialize Auth
	auth.NewAuth()

	// Auto Migrate
	err := database.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// Logging middleware
	loggingMiddleware := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next(sw, r)
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start))
		}
	}

	// Auth Routes Wrapper to inject provider=google
	googleAuth := func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		q.Add("provider", "google")
		r.URL.RawQuery = q.Encode()
		handlers.AuthHandler(w, r)
	}

	googleCallback := func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		q.Add("provider", "google")
		r.URL.RawQuery = q.Encode()
		handlers.AuthCallbackHandler(w, r)
	}

	http.HandleFunc("/api/analyze", loggingMiddleware(enableCORS(middleware.AuthMiddleware(handlers.AnalyzeHandler))))
	http.HandleFunc("/api/optimize", loggingMiddleware(enableCORS(middleware.AuthMiddleware(handlers.OptimizeHandler))))
	http.HandleFunc("/api/me", loggingMiddleware(enableCORS(middleware.AuthMiddleware(handlers.GetCurrentUser))))

	http.HandleFunc("/auth/google", loggingMiddleware(googleAuth))
	http.HandleFunc("/auth/google/callback", loggingMiddleware(googleCallback))
	http.HandleFunc("/auth/signup", loggingMiddleware(enableCORS(handlers.SignupHandler)))
	http.HandleFunc("/auth/logout", loggingMiddleware(enableCORS(handlers.LogoutHandler)))

	log.Println("Server executing on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
