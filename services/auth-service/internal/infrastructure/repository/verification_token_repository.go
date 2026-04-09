package repository

import (
	"database/sql"

	"xyliving-be/services/auth-service/internal/domain"
)

type verificationTokenRepository struct {
	db *sql.DB
}

func NewVerificationTokenRepository(db *sql.DB) domain.VerificationTokenRepository {
	return &verificationTokenRepository{db: db}
}

func (r *verificationTokenRepository) Create(token *domain.VerificationToken) error {
	query := `
		INSERT INTO verification_tokens (
			user_id,
			token_hash,
			purpose,
			expires_at
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, purpose)
		DO UPDATE SET
			token_hash = EXCLUDED.token_hash,
			expires_at = EXCLUDED.expires_at,
			used_at = NULL,
			created_at = now()
		RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		token.UserID,
		token.TokenHash,
		token.Purpose,
		token.ExpiresAt,
	).Scan(&token.ID, &token.CreatedAt)
}

func (r *verificationTokenRepository) FindValid(hash, purpose string) (*domain.VerificationToken, error) {
	query := `
		SELECT id, user_id, token_hash, purpose, expires_at, used_at, created_at
		FROM verification_tokens
		WHERE token_hash = $1
		  AND purpose = $2
		  AND used_at IS NULL
		  AND expires_at > NOW()
		LIMIT 1
	`

	row := r.db.QueryRow(query, hash, purpose)

	var t domain.VerificationToken

	err := row.Scan(
		&t.ID,
		&t.UserID,
		&t.TokenHash,
		&t.Purpose,
		&t.ExpiresAt,
		&t.UsedAt,
		&t.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, domain.ErrInvalidToken 
	}
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *verificationTokenRepository) MarkUsed(id string) error {
	query := `
		UPDATE verification_tokens
		SET used_at = NOW()
		WHERE id = $1
		  AND used_at IS NULL
	`

	res, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return domain.ErrTokenAlreadyUsed
	}

	return nil
}
