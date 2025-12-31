package captcha

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"

	"resume-matcher/internal/logger"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// ErrCaptchaFailed is returned for all CAPTCHA verification failures
// to prevent leaking implementation details to clients
var ErrCaptchaFailed = errors.New("captcha verification failed")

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

	// Skip verification in test mode - but NEVER in production
	skipVerify := os.Getenv("CAPTCHA_SKIP_VERIFY") == "true"
	appEnv := os.Getenv("APP_ENV")

	if skipVerify {
		if appEnv == "production" || appEnv == "prod" {
			// CRITICAL: Never allow CAPTCHA skip in production
			logger.Error(ctx, "captcha_skip_blocked_in_production",
				errors.New("CAPTCHA_SKIP_VERIFY=true is not allowed in production"))
			// Continue with normal verification instead of skipping
		} else {
			slog.WarnContext(ctx, "turnstile_verification_skipped",
				slog.String("env", appEnv),
				slog.String("reason", "CAPTCHA_SKIP_VERIFY=true"),
			)
			return nil
		}
	}

	secretKey := os.Getenv("TURNSTILE_SECRET_KEY")
	if secretKey == "" {
		err := errors.New("TURNSTILE_SECRET_KEY not set")
		logger.Error(ctx, "turnstile_configuration_error", err)
		return ErrCaptchaFailed
	}

	form := url.Values{}
	form.Add("secret", secretKey)
	form.Add("response", token)
	if ip != "" {
		form.Add("remoteip", ip)
	}

	resp, err := http.PostForm(turnstileVerifyURL, form)
	if err != nil {
		logger.Error(ctx, "turnstile_api_request_failed", err)
		return ErrCaptchaFailed
	}
	defer resp.Body.Close()

	var result TurnstileResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		logger.Error(ctx, "turnstile_response_decode_failed", err)
		return ErrCaptchaFailed
	}

	if !result.Success {
		logger.Error(ctx, "turnstile_verification_failed", errors.New("verification failed"),
			slog.Any("error_codes", result.ErrorCodes),
			slog.String("hostname", result.Hostname),
		)
		return ErrCaptchaFailed
	}

	// Validate hostname if configured
	expectedHostname := os.Getenv("EXPECTED_HOSTNAME")
	if expectedHostname == "" {
		// Try to extract from FRONTEND_URL
		frontendURL := os.Getenv("FRONTEND_URL")
		if frontendURL != "" {
			if u, err := url.Parse(frontendURL); err == nil {
				expectedHostname = u.Hostname()
			}
		}
	}

	if expectedHostname != "" && !strings.EqualFold(result.Hostname, expectedHostname) {
		logger.Error(ctx, "turnstile_hostname_mismatch", errors.New("hostname mismatch"),
			slog.String("expected", expectedHostname),
			slog.String("actual", result.Hostname),
			slog.String("ip", ip),
		)
		return ErrCaptchaFailed
	}

	slog.InfoContext(ctx, "turnstile_verification_success",
		slog.String("challenge_ts", result.ChallengeTS),
		slog.String("hostname", result.Hostname),
	)
	return nil
}
