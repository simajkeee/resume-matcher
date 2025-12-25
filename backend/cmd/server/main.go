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
	"resume-matcher/internal/services/mail"
	"resume-matcher/internal/services/verification"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	// Connect to Database
	database.ConnectDB()

	// Auto Migrate
	err = database.DB.AutoMigrate(&models.User{}, &models.RefreshToken{}, &models.VerificationToken{})
	if err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// Create repositories
	userRepo := models.NewUserRepository()
	refreshTokenRepo := models.NewRefreshTokenRepository()
	verificationTokenRepo := models.NewVerificationTokenRepository()
	// Create services
	accessTokenExpiryStr := os.Getenv("ACCESS_TOKEN_EXPIRY")
	accessTokenExpiry := 15 * time.Minute
	if accessTokenExpiryStr != "" {
		if d, err := time.ParseDuration(accessTokenExpiryStr); err == nil {
			accessTokenExpiry = d
		} else {
			log.Printf("Invalid ACCESS_TOKEN_EXPIRY format: %v, defaulting to 15m", err)
		}
	}

	mailFrom := os.Getenv("MAIL_FROM")
	var mailService mail.Service
	if os.Getenv("APP_ENV") == "production" {
		mailService = mail.NewResendService(os.Getenv("RESEND_API_KEY"), mailFrom)
	} else {
		mailService = mail.NewMailtrapService(os.Getenv("MAILTRAP_API_KEY"), mailFrom)
	}

	verificationService := verification.NewVerificationService(verificationTokenRepo, userRepo, mailService)

	authService := auth.NewAuthService(userRepo, refreshTokenRepo, verificationService, os.Getenv("JWT_SECRET"), accessTokenExpiry)
	googleAuthService := auth.NewGoogleAuthService()
	googleAuthService.NewAuth()
	// Create handlers
	authHandler := handlers.NewAuthHandler(authService)
	googleAuthHandler := handlers.NewGoogleAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userRepo)

	// Initialize router
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.LoggingMiddleware)

	// Public routes
	authRouter := r.PathPrefix("/api/auth").Subrouter()
	authRouter.HandleFunc("/login", authHandler.Login).Methods("POST")
	authRouter.HandleFunc("/logout", authHandler.Logout).Methods("POST")
	// add rate limiting 5 signups per hour.
	// if email is already registered, send a message to the user that they need to verify their email
	authRouter.HandleFunc("/register", authHandler.Register).Methods("POST")
	authRouter.HandleFunc("/verify", authHandler.VerifyEmail).Methods("GET")
	authRouter.HandleFunc("/refresh", authHandler.RefreshToken).Methods("POST")
	authRouter.HandleFunc("/resend-verification", authHandler.ResendVerification).Methods("POST")
	authRouter.HandleFunc("/google", googleAuthHandler.GoogleAuthHandler)
	authRouter.HandleFunc("/google/callback", googleAuthHandler.GoogleAuthCallbackHandler)

	// Protected routes
	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(authService))
	protected.HandleFunc("/profile", userHandler.Profile).Methods("GET")

	protected.HandleFunc("/analyze", handlers.AnalyzeHandler).Methods("POST")
	protected.HandleFunc("/optimize", handlers.OptimizeHandler).Methods("POST")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.CORS(r)))
}
