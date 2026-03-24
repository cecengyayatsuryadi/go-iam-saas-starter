package service

import (
	"context"
	"time"

	"iam/internal/model"
	"iam/internal/repository"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) (int64, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByID(ctx context.Context, id int64) (*model.User, error)
	CreateRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error
	DeleteRefreshToken(ctx context.Context, token string) error
	GetRefreshToken(ctx context.Context, token string) (int64, time.Time, error)
}

type TenantRepository interface {
	CreateTenant(ctx context.Context, tenant *model.Tenant) (int64, error)
}

// default implementations
type defaultUserRepository struct{}

func (d *defaultUserRepository) CreateUser(ctx context.Context, user *model.User) (int64, error) {
	return repository.CreateUser(ctx, user)
}

func (d *defaultUserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	return repository.GetUserByEmail(ctx, email)
}

func (d *defaultUserRepository) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	return repository.GetUserByID(ctx, id)
}

func (d *defaultUserRepository) CreateRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	return repository.CreateRefreshToken(ctx, userID, token, expiresAt)
}

func (d *defaultUserRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	return repository.DeleteRefreshToken(ctx, token)
}

func (d *defaultUserRepository) GetRefreshToken(ctx context.Context, token string) (int64, time.Time, error) {
	return repository.GetRefreshToken(ctx, token)
}

type defaultTenantRepository struct{}

func (d *defaultTenantRepository) CreateTenant(ctx context.Context, tenant *model.Tenant) (int64, error) {
	return repository.CreateTenant(ctx, tenant)
}

var (
	userRepo   UserRepository   = &defaultUserRepository{}
	tenantRepo TenantRepository = &defaultTenantRepository{}
)
