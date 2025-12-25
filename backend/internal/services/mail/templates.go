package mail

import (
	"fmt"
	"os"
)

func getVerificationEmailData(token string) (subject, html, text string) {
	url := fmt.Sprintf("%s/verify?token=%s", os.Getenv("FRONTEND_URL"), token)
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
	url := fmt.Sprintf("%s/reset-password?token=%s", os.Getenv("FRONTEND_URL"), token)
	subject = "Reset your password"
	html = fmt.Sprintf(`
		<h1>Reset your password</h1>
		<p>Click the link below to reset your password:</p>
		<a href="%s">Reset Password</a>
	`, url)
	text = fmt.Sprintf("Please reset your password: %s", url)
	return
}
