package captcha

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"

	"resume-matcher/internal/logger"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

type TurnstileResponse struct {
	Success     bool     `json:"success"`
	ErrorCodes  []string `json:"error-codes"`
	ChallengeTS string   `json:"challenge_ts"`
	Hostname    string   `json:"hostname"`
}

func VerifyToken(ctx context.Context, token, ip string) error {
	slog.InfoContext(ctx, "turnstile_verification_start",
		slog.String("ip", ip),
	)

	// Skip verification in test mode
	if os.Getenv("CAPTCHA_SKIP_VERIFY") == "true" {
		slog.InfoContext(ctx, "turnstile_verification_skipped_test_mode")
		return nil
	}

	secretKey := os.Getenv("TURNSTILE_SECRET_KEY")
	if secretKey == "" {
		err := fmt.Errorf("TURNSTILE_SECRET_KEY not set")
		logger.Error(ctx, "turnstile_configuration_error", err)
		return err
	}

	form := url.Values{}
	form.Add("secret", secretKey)
	form.Add("response", token)
	if ip != "" {
		form.Add("remoteip", ip)
	}

	resp, err := http.PostForm(turnstileVerifyURL, form)
	if err != nil {
		err := fmt.Errorf("failed to verify turnstile token: %v", err)
		logger.Error(ctx, "turnstile_api_request_failed", err)
		return err
	}
	defer resp.Body.Close()

	var result TurnstileResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		err := fmt.Errorf("failed to decode turnstile response: %v", err)
		logger.Error(ctx, "turnstile_response_decode_failed", err)
		return err
	}

	if !result.Success {
		err := fmt.Errorf("turnstile verification failed: %v", result.ErrorCodes)
		logger.Error(ctx, "turnstile_verification_failed", err,
			slog.Any("error_codes", result.ErrorCodes),
			slog.String("hostname", result.Hostname),
		)
		return err
	}

	slog.InfoContext(ctx, "turnstile_verification_success",
		slog.String("challenge_ts", result.ChallengeTS),
		slog.String("hostname", result.Hostname),
	)
	return nil
}
