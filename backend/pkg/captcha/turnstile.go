package captcha

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

type TurnstileResponse struct {
	Success     bool     `json:"success"`
	ErrorCodes  []string `json:"error-codes"`
	ChallengeTS string   `json:"challenge_ts"`
	Hostname    string   `json:"hostname"`
}

func VerifyToken(token, ip string) error {
	// Skip verification in test mode
	if os.Getenv("CAPTCHA_SKIP_VERIFY") == "true" {
		return nil
	}

	secretKey := os.Getenv("TURNSTILE_SECRET_KEY")
	if secretKey == "" {
		return fmt.Errorf("TURNSTILE_SECRET_KEY not set")
	}

	form := url.Values{}
	form.Add("secret", secretKey)
	form.Add("response", token)
	if ip != "" {
		form.Add("remoteip", ip)
	}

	resp, err := http.PostForm(turnstileVerifyURL, form)
	if err != nil {
		return fmt.Errorf("failed to verify turnstile token: %v", err)
	}
	defer resp.Body.Close()

	var result TurnstileResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode turnstile response: %v", err)
	}

	if !result.Success {
		return fmt.Errorf("turnstile verification failed: %v", result.ErrorCodes)
	}

	return nil
}
