package repository

import (
	"database/sql"
	"xyliving-be/services/auth-service/internal/domain"
)

type identityRepo struct {
	db *sql.DB
}

func NewIdentityRepository(db *sql.DB) domain.IdentityRepository {
	return &identityRepo{db: db}
}

func (r *identityRepo) Create(identity *domain.Identity) error {
	query := `
	INSERT INTO identities (user_id, provider, email, password_hash, identity_verified)
	VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(query,
		identity.UserID,
		identity.Provider,
		identity.Email,
		identity.PasswordHash,
		identity.EmailVerified,
	)

	return err
}

func (r *identityRepo) FindByEmail(provider, email string) (*domain.Identity, error) {
	query := `
	SELECT id, user_id, email, password_hash
	FROM identities
	WHERE provider = $1 AND email = $2
	`

	row := r.db.QueryRow(query, provider, email)

	var i domain.Identity
	err := row.Scan(&i.ID, &i.UserID, &i.Email, &i.PasswordHash)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &i, nil
}
