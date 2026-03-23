package repository

import (
	"context"
	"iam/internal/database"
	"iam/internal/model"
)

func CreateUser(ctx context.Context, user *model.User) (int64, error) {
	query := `INSERT INTO users (username, email, password_hash, tenant_id) 
	          VALUES ($1, $2, $3, $4) RETURNING id`
	var id int64
	err := database.Conn.QueryRow(ctx, query, user.Username, user.Email, user.PasswordHash, user.TenantID).Scan(&id)
	return id, err
}

func GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	query := `SELECT id, email, password_hash, tenant_id FROM users WHERE email = $1`
	err := database.Conn.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.TenantID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserPermissions(ctx context.Context, userID int64) ([]string, error) {
	query := `
		SELECT p.name 
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = $1
	`
	rows, err := database.Conn.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []string
	for rows.Next() {
		var pName string
		if err := rows.Scan(&pName); err != nil {
			return nil, err
		}
		permissions = append(permissions, pName)
	}
	return permissions, nil
}
