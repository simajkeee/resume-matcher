package mail

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
)

type MailtrapService struct {
	apiKey string
	from   string
}

func NewMailtrapService(apiKey, from string) Service {
	return &MailtrapService{
		apiKey: apiKey,
		from:   from,
	}
}

type mailtrapSender struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type mailtrapRecipient struct {
	Email string `json:"email"`
}

type mailtrapRequest struct {
	From     mailtrapSender      `json:"from"`
	To       []mailtrapRecipient `json:"to"`
	Subject  string              `json:"subject"`
	Text     string              `json:"text"`
	HTML     string              `json:"html"`
	Category string              `json:"category,omitempty"`
}

func (s *MailtrapService) SendVerificationEmail(to string, token string) error {
	if s.apiKey == "" {
		return errors.New("mailtrap api key is empty")
	}

	verifyURL := fmt.Sprintf("%s/verify?token=%s", os.Getenv("FRONTEND_URL"), token)
	htmlContent := fmt.Sprintf(`
		<h1>Verify your email</h1>
		<p>Click the link below to verify your email address:</p>
		<a href="%s">Verify Email</a>
	`, verifyURL)

	reqBody := mailtrapRequest{
		From: mailtrapSender{
			Email: s.from,
			Name:  "Resume Matcher",
		},
		To: []mailtrapRecipient{
			{Email: to},
		},
		Subject: "Verify your email",
		HTML:    htmlContent,
		Text:    fmt.Sprintf("Please verify your email: %s", verifyURL),
	}

	jsonBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	// Assuming standard Mailtrap Send API
	endpoint := "https://sandbox.api.mailtrap.io/api/send/4276706"
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("mailtrap api error: status %d", resp.StatusCode)
	}

	return nil
}
