package mail

// Service defines the interface for sending emails
type Service interface {
	SendVerificationEmail(to string, token string) error
	SendPasswordResetEmail(to string, token string) error
}
