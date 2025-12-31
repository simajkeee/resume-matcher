package mail

import (
	"fmt"
	"os"
	"strings"
)

func getBaseURL() string {
	url := os.Getenv("FRONTEND_URL")
	host := os.Getenv("HOST")

	// If HOST is set and FRONTEND_URL is default/empty, prefer HOST
	if host != "" {
		if url == "" || url == "http://localhost:3000" {
			url = host
		}
	}

	if url == "" {
		url = "http://localhost:3000"
	}

	// Ensure scheme
	if !strings.HasPrefix(url, "http") {
		if strings.Contains(url, "localhost") {
			url = "http://" + url
		} else {
			url = "https://" + url
		}
	}

	return strings.TrimRight(url, "/")
}

func getVerificationEmailData(token string) (subject, html, text string) {
	url := fmt.Sprintf("%s/verify?token=%s", getBaseURL(), token)
	subject = "Verify your email"
	html = fmt.Sprintf(`
		<h1>Verify your email</h1>
		<p>Click the link below to verify your email address:</p>
		<a href="%s">Verify Email</a>
	`, url)
	text = fmt.Sprintf("Please verify your email: %s", url)
	return
}

func getPasswordResetEmailData(token string) (subject, html, text string) {
	url := fmt.Sprintf("%s/reset-password?token=%s", getBaseURL(), token)
	subject = "Reset your password"
	html = fmt.Sprintf(`
		<h1>Reset your password</h1>
		<p>Click the link below to reset your password:</p>
		<a href="%s">Reset Password</a>
	`, url)
	text = fmt.Sprintf("Please reset your password: %s", url)
	return
}
