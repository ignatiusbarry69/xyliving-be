package repository

import (
	"database/sql"
	"xyliving-be/services/auth-service/internal/domain"
)

type roleRepo struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) domain.RoleRepository {
	return &roleRepo{db: db}
}

func (r *roleRepo) GetRolesByUserID(userID string) ([]string, error) {
	query := `
	SELECT r.name
	FROM user_roles ur
	JOIN roles r ON ur.role_id = r.id
	WHERE ur.user_id = $1
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (r *roleRepo) AssignRole(userID string, roleName string) error {
	query := `
	INSERT INTO user_roles (user_id, role_id)
	SELECT $1, id FROM roles WHERE name = $2
	`
	_, err := r.db.Exec(query, userID, roleName)
	return err
}
