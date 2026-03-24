package repository

import (
	"context"
	"time"
	"iam/internal/database"
	"iam/internal/model"
)

func CreateUser(ctx context.Context, user *model.User) (int64, error) {
	query := `INSERT INTO users (username, email, password_hash, tenant_id) 
	          VALUES ($1, $2, $3, $4) RETURNING id`
	var id int64
	err := database.Pool.QueryRow(ctx, query, user.Username, user.Email, user.PasswordHash, user.TenantID).Scan(&id)
	return id, err
}

func GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	query := `SELECT id, email, password_hash, tenant_id FROM users WHERE email = $1`
	err := database.Pool.QueryRow(ctx, query, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.TenantID)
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
	rows, err := database.Pool.Query(ctx, query, userID)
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

func CreateRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)`
	_, err := database.Pool.Exec(ctx, query, userID, token, expiresAt)
	return err
}

func DeleteRefreshToken(ctx context.Context, token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = $1`
	_, err := database.Pool.Exec(ctx, query, token)
	return err
}

func GetRefreshToken(ctx context.Context, token string) (int64, time.Time, error) {
	var userID int64
	var expiresAt time.Time
	query := `SELECT user_id, expires_at FROM refresh_tokens WHERE token = $1`
	err := database.Pool.QueryRow(ctx, query, token).Scan(&userID, &expiresAt)
	return userID, expiresAt, err
}

func GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	var user model.User
	query := `SELECT id, username, email, tenant_id FROM users WHERE id = $1`
	err := database.Pool.QueryRow(ctx, query, id).Scan(&user.ID, &user.Username, &user.Email, &user.TenantID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
