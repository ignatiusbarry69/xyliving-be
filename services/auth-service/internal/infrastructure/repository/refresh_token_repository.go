package repository

import (
	"database/sql"
	"xyliving-be/services/auth-service/internal/domain"
)

type refreshTokenRepo struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) domain.RefreshTokenRepository {
	return &refreshTokenRepo{db: db}
}

func (r *refreshTokenRepo) Create(token *domain.RefreshToken) error {
	query := `
	INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
	).Scan(&token.ID, &token.CreatedAt)
}

func (r *refreshTokenRepo) FindByHash(hash string) (*domain.RefreshToken, error) {
	query := `
	SELECT id, user_id, token_hash, expires_at, revoked_at
	FROM refresh_tokens
	WHERE token_hash = $1
	`

	row := r.db.QueryRow(query, hash)

	var t domain.RefreshToken
	err := row.Scan(
		&t.ID,
		&t.UserID,
		&t.TokenHash,
		&t.ExpiresAt,
		&t.RevokedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &t, nil
}

func (r *refreshTokenRepo) Revoke(id string) error {
	query := `
	UPDATE refresh_tokens
	SET revoked_at = now()
	WHERE id = $1
	`
	_, err := r.db.Exec(query, id)
	return err
}
