package domain

type AuthEventSender interface {
	SendActivationEmail(to, token string) error
}
