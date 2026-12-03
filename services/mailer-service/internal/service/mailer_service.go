package service

import (
	"fmt"
	"log"
	"xyliving-be/services/mailer-service/internal/domain"
)


type MailerService struct {
	client domain.SmtpClient
	feUrl string
}

func NewMailerService(c domain.SmtpClient, feUrl string) *MailerService {
	return &MailerService{
		client: c,
		feUrl: feUrl,
	}
}

func (s *MailerService) SendVerificationEmail(email, token string) error {
	link := fmt.Sprintf("%s/verify?token=%s", s.feUrl, token)

	log.Printf("verifaccountlink: %s",link)
	body := fmt.Sprintf(`
		<h1>Verify your account</h1>
		<p>Click below:</p>
		<p>%s</p>
	`, link)

		//<a href="%s">Verify Account</a>
	return s.client.Send(email, "Verify your account", body)
}

func (s *MailerService) SendPasswordReset(email, token string) error {
	link := fmt.Sprintf("%s/reset-password?token=%s", s.feUrl, token)
	log.Printf("resetpwlink: %s",link)
	body := fmt.Sprintf(`
		<h1>Reset your password</h1>
		<p>Click below:</p>
		<a href="%s">Reset Password</a>
	`, link)

	return s.client.Send(email, "Reset your password", body)
}
