package domain

import "time"

type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
}

type VerificationToken struct {
	ID         string
	UserID     string
	TokenHash  string
	Purpose    string
	ExpiresAt  time.Time
	UsedAt     *time.Time
	CreatedAt  time.Time
}
