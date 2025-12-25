package mail

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	subject, html, text := getVerificationEmailData(token)
	return s.sendEmail(to, subject, html, text)
}

func (s *MailtrapService) SendPasswordResetEmail(to string, token string) error {
	subject, html, text := getPasswordResetEmailData(token)
	return s.sendEmail(to, subject, html, text)
}

func (s *MailtrapService) sendEmail(to, subject, html, text string) error {
	if s.apiKey == "" {
		return errors.New("mailtrap api key is empty")
	}

	reqBody := mailtrapRequest{
		From: mailtrapSender{
			Email: s.from,
			Name:  "Resume Matcher",
		},
		To: []mailtrapRecipient{
			{Email: to},
		},
		Subject: subject,
		HTML:    html,
		Text:    text,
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
