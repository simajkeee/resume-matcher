package mail

import (
	"fmt"
	"os"

	"github.com/resend/resend-go/v2"
)

type ResendService struct {
	client *resend.Client
	from   string
}

func NewResendService(apiKey, from string) Service {
	client := resend.NewClient(apiKey)
	return &ResendService{
		client: client,
		from:   from,
	}
}

func (s *ResendService) SendVerificationEmail(to string, token string) error {
	verifyURL := fmt.Sprintf("%s/verify?token=%s", os.Getenv("FRONTEND_URL"), token)
	htmlContent := fmt.Sprintf(`
		<h1>Verify your email</h1>
		<p>Click the link below to verify your email address:</p>
		<a href="%s">Verify Email</a>
	`, verifyURL)

	params := &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{to},
		Subject: "Verify your email",
		Html:    htmlContent,
	}

	_, err := s.client.Emails.Send(params)
	if err != nil {
		return err
	}
	return nil
}
