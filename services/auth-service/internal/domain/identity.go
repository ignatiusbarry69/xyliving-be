package domain

type Identity struct {
	ID               string
	UserID           string
	Provider         string // "local"
	Email            string
	PasswordHash     *string
	EmailVerified    bool
}
