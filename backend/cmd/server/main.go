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
	"resume-matcher/internal/payment"
	"resume-matcher/internal/services/mail"
	"resume-matcher/internal/services/verification"

	"golang.org/x/time/rate"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"

	"resume-matcher/internal/logger"
)

func main() {
	// Load .env.local first (if exists), then .env as fallback
	// .env.local values take precedence over .env
	_ = godotenv.Load(".env.local")
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	// Initialize Logger
	logger.Setup(os.Getenv("APP_ENV"))

	// Connect to Database
	database.ConnectDB()

	// Auto Migrate
	err = database.DB.AutoMigrate(
		&models.User{},
		&models.RefreshToken{},
		&models.VerificationToken{},
		&models.PasswordResetToken{},
		&models.Payment{},
		&models.ProcessedWebhook{},
		&models.CreditTransaction{},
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
	)

	auth.NewGoogleAuthService()
	authHandler := handlers.NewAuthHandler(authService)
	googleAuthHandler := handlers.NewGoogleAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userRepo)

	paymentRepo := models.NewPaymentRepository()
	paymentService := payment.NewService(os.Getenv("NOWPAYMENTS_API_KEY"), os.Getenv("NOWPAYMENTS_IPN_SECRET"))
	paymentHandler := handlers.NewPaymentHandler(paymentService, paymentRepo, userRepo)
	resumeHandler := handlers.NewResumeHandler(userRepo, paymentRepo)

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
	// Payment: 1 req/min, burst 3 (prevent payment spam)
	paymentLimiter := middleware.NewIPRateLimiter(rate.Every(1*time.Minute), 3)

	generalRateLimit := middleware.RateLimitMiddleware(generalLimiter)
	strictRateLimit := middleware.RateLimitMiddleware(strictLimiter)
	loginRateLimit := middleware.RateLimitMiddleware(loginLimiter)
	paymentRateLimit := middleware.RateLimitMiddleware(paymentLimiter)

	// Public routes
	// Webhooks - Specific handling, strictly rate limited but effectively public logic
	r.Handle("/api/webhooks/nowpayments", generalRateLimit(http.HandlerFunc(paymentHandler.WebhookHandler))).Methods("POST")
    r.Handle("/api/payment/min-amount", generalRateLimit(http.HandlerFunc(paymentHandler.GetMinAmountHandler)))

	authRouter := r.PathPrefix("/api/auth").Subrouter()

	// Apply General Rate Limit by default or selectively?
	// Mux middleware applies to all routes on the router.
	// We can't mix easily on the same router if we use .Use().
	// So we will wrap handlers individually or group them.

	// Login -> Login Specific Limit
	authRouter.Handle("/login", loginRateLimit(http.HandlerFunc(authHandler.Login))).Methods("POST")
	authRouter.Handle("/refresh", generalRateLimit(http.HandlerFunc(authHandler.RefreshToken))).Methods("POST")
	authRouter.Handle("/verify", strictRateLimit(http.HandlerFunc(authHandler.VerifyEmail))).Methods("GET")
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

	protected.HandleFunc("/analyze", resumeHandler.AnalyzeHandler).Methods("POST")
	protected.HandleFunc("/optimize", resumeHandler.OptimizeHandler).Methods("POST")
	protected.Handle("/payment/create", paymentRateLimit(http.HandlerFunc(paymentHandler.CreatePaymentHandler))).Methods("POST")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on localhost:%s", port)
	// Apply CORS first, then CSRF protection
	handler := middleware.CORS(middleware.CSRFProtection(r))
	log.Fatal(http.ListenAndServe(":" + port, handler))
}
