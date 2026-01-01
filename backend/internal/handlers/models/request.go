package models

import (
	"unicode"

	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New()
	Validate.RegisterValidation("password_complexity", validatePasswordComplexity)
}

func validatePasswordComplexity(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	var (
		hasUpper   = false
		hasSpecial = false
	)
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	return hasUpper && hasSpecial
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RegisterRequest struct {
	Email           string `json:"email" validate:"required,email"`
	Username        string `json:"username" validate:"required,min=3"`
	Password        string `json:"password" validate:"required,min=8,password_complexity"`
	ConfirmPassword string `json:"confirm_password" validate:"required,min=8,password_complexity"`
	CaptchaToken    string `json:"captcha_token" validate:"required"`
}

type ResumeJobRequest struct {
	Resume  string `json:"resume" validate:"required"`
	JobDesc string `json:"job_desc" validate:"required"`
}

type OptimizeRequest struct {
	Resume          string   `json:"resume" validate:"required"`
	JobDesc         string   `json:"job_desc" validate:"required"`
	MissingKeywords []string `json:"missing_keywords"`
}

// RefreshRequest represents the refresh token payload
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type ForgotPasswordRequest struct {
	Email        string `json:"email" validate:"required,email"`
	CaptchaToken string `json:"captcha_token" validate:"required"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" validate:"required"`
	Password string `json:"password" validate:"required,min=8,password_complexity"`
}
