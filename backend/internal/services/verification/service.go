package verification

import (
	"errors"
	"fmt"
	"resume-matcher/internal/models"
	"resume-matcher/internal/services/mail"
	"resume-matcher/pkg/crypto"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

type Service interface {
	InitiateVerification(userID uuid.UUID, email string) error
	VerifyEmail(token string) error
	ResendVerification(email string) error
}

type VerificationService struct {
	verificationTokenRepo models.VerificationTokenRepository
	userRepo              models.UserRepository
	mailService           mail.Service
}

func NewVerificationService(verificationTokenRepo models.VerificationTokenRepository, userRepo models.UserRepository, mailService mail.Service) Service {
	return &VerificationService{
		verificationTokenRepo: verificationTokenRepo,
		userRepo:              userRepo,
		mailService:           mailService,
	}
}

func (s *VerificationService) InitiateVerification(userID uuid.UUID, email string) error {
	// Generate verification token
	token, err := crypto.GenerateSecureToken(32)
	if err != nil {
		return err
	}

	// Save verification token (24 hours expiry)
	_, err = s.verificationTokenRepo.CreateToken(userID, token, 24*time.Hour)
	if err != nil {
		return err
	}

	// Send verification email
	if err := s.mailService.SendVerificationEmail(email, token); err != nil {
		// Log error but don't fail registration? Ideally we should probably rollback or retry.
		// For now returning error is safer so user knows something went wrong.
		// Since this is now a separate service call, the caller (AuthService) decides how to handle failure.
		// But in InitiateVerification, we just return the error.
		return fmt.Errorf("failed to send verification email: %w", err)
	}

	return nil
}

func (s *VerificationService) VerifyEmail(tokenString string) error {
	// Get token
	token, err := s.verificationTokenRepo.GetToken(tokenString)
	if err != nil {
		return ErrInvalidToken
	}

	// Check expiration
	if crypto.IsTokenExpired(token.ExpiresAt) {
		return ErrExpiredToken
	}

	// Get user
	user, err := s.userRepo.GetUserByID(token.UserID)
	if err != nil {
		return err
	}

	// Update user verification status
	if err := s.userRepo.UpdateUserVerified(user.ID, true); err != nil {
		return err
	}

	// Delete used token
	if err := s.verificationTokenRepo.DeleteToken(tokenString); err != nil {
		// Log error without exposing the token value
		fmt.Printf("failed to delete verification token for user %s: %v\n", user.ID.String(), err)
	}

	return nil
}

func (s *VerificationService) ResendVerification(email string) error {
	user, err := s.userRepo.GetUnverifiedUserByEmailNoProvider(email)
	if err != nil {
		return err
	}

	if user.IsVerified {
		return errors.New("email already verified")
	}

	return s.InitiateVerification(user.ID, user.Email)
}
