package mail

import (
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
	subject, html, _ := getVerificationEmailData(token)
	return s.sendEmail(to, subject, html)
}

func (s *ResendService) SendPasswordResetEmail(to string, token string) error {
	subject, html, _ := getPasswordResetEmailData(token)
	return s.sendEmail(to, subject, html)
}

func (s *ResendService) sendEmail(to, subject, html string) error {
	params := &resend.SendEmailRequest{
		From:    s.from,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	}

	_, err := s.client.Emails.Send(params)
	return err
}
