package repository

import (
	"database/sql"
	"xyliving-be/services/auth-service/internal/domain"
)

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(user *domain.User) error {
	query := `
	INSERT INTO users (id, status)
	VALUES (gen_random_uuid(), $1)
	RETURNING id, created_at, updated_at
	`

	return r.db.QueryRow(query, user.Status).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepo) GetByID(id string) (*domain.User, error) {
	query := `
	SELECT id, status
	FROM users
	WHERE id = $1
	`

	var u domain.User
	err := r.db.QueryRow(query, id).Scan(&u.ID, &u.Status)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (r *userRepo) UpdateStatus(userID string, status domain.UserStatus) error {
	query := `
	UPDATE users
	SET status = $2
	WHERE id = $1
	`
	_, err := r.db.Exec(query, userID, status)
	return err
}
