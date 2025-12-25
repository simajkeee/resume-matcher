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

	"golang.org/x/time/rate"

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
	err = database.DB.AutoMigrate(
		&models.User{},
		&models.RefreshToken{},
		&models.VerificationToken{},
		&models.PasswordResetToken{},
	)
	if err != nil {
		log.Fatalf("Failed to auto migrate: %v", err)
	}

	// Create repositories
	userRepo := models.NewUserRepository()
	refreshTokenRepo := models.NewRefreshTokenRepository()
	verificationTokenRepo := models.NewVerificationTokenRepository()
	passwordResetTokenRepo := models.NewPasswordResetTokenRepository()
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

	authService := auth.NewAuthService(
		userRepo,
		refreshTokenRepo,
		passwordResetTokenRepo,
		verificationService,
		mailService,
		os.Getenv("JWT_SECRET"),
		accessTokenExpiry,
	)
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

	// Rate Limiter
	// General: 5 req/s, burst 10
	generalLimiter := middleware.NewIPRateLimiter(rate.Limit(5), 10)
	// Strict (Email triggers): 1 req/30s, burst 3
	strictLimiter := middleware.NewIPRateLimiter(rate.Every(30*time.Second), 3)
	// Login: 5 reqs / 10 mins (1 req every 2 mins, burst 5)
	loginLimiter := middleware.NewIPRateLimiter(rate.Every(2*time.Minute), 5)

	generalRateLimit := middleware.RateLimitMiddleware(generalLimiter)
	strictRateLimit := middleware.RateLimitMiddleware(strictLimiter)
	loginRateLimit := middleware.RateLimitMiddleware(loginLimiter)

	// Public routes
	authRouter := r.PathPrefix("/api/auth").Subrouter()

	// Apply General Rate Limit by default or selectively?
	// Mux middleware applies to all routes on the router.
	// We can't mix easily on the same router if we use .Use().
	// So we will wrap handlers individually or group them.

	// Login -> Login Specific Limit
	authRouter.Handle("/login", loginRateLimit(http.HandlerFunc(authHandler.Login))).Methods("POST")
	authRouter.Handle("/refresh", generalRateLimit(http.HandlerFunc(authHandler.RefreshToken))).Methods("POST")
	authRouter.Handle("/verify", generalRateLimit(http.HandlerFunc(authHandler.VerifyEmail))).Methods("GET")
	authRouter.Handle("/logout", generalRateLimit(http.HandlerFunc(authHandler.Logout))).Methods("POST")
	// Register, Resend -> Strict
	authRouter.Handle("/register", strictRateLimit(http.HandlerFunc(authHandler.Register))).Methods("POST")
	authRouter.Handle("/register", strictRateLimit(http.HandlerFunc(authHandler.Register))).Methods("POST")
	authRouter.Handle("/resend-verification", strictRateLimit(http.HandlerFunc(authHandler.ResendVerification))).Methods("POST")
	// Forgot Password -> Strict (prevent enumeration/spam)
	authRouter.Handle("/forgot-password", strictRateLimit(http.HandlerFunc(authHandler.ForgotPassword))).Methods("POST")
	authRouter.Handle("/change-password", strictRateLimit(http.HandlerFunc(authHandler.ResetPassword))).Methods("POST")

	// Google Auth -> General
	authRouter.Handle("/google", generalRateLimit(http.HandlerFunc(googleAuthHandler.GoogleAuthHandler)))
	authRouter.Handle("/google/callback", generalRateLimit(http.HandlerFunc(googleAuthHandler.GoogleAuthCallbackHandler)))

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
