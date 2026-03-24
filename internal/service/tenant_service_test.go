package service

import (
	"context"
	"errors"
	"testing"

	"iam/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestRegisterTenant(t *testing.T) {
	mockUserRepo, mockTenantRepo := setupTest()
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		tenantName := "Test Tenant"
		domain := "test.example.com"
		username := "admin"
		email := "admin@test.example.com"
		password := "password123"

		var tenantID int64 = 1
		var userID int64 = 2

		mockTenantRepo.On("CreateTenant", ctx, mock.MatchedBy(func(tenant *model.Tenant) bool {
			return tenant.Name == tenantName && tenant.Domain == domain && tenant.SubscriptionPlan == "free"
		})).Return(tenantID, nil).Once()

		mockUserRepo.On("CreateUser", ctx, mock.MatchedBy(func(user *model.User) bool {
			return user.Username == username && user.Email == email && *user.TenantID == tenantID
		})).Return(userID, nil).Once()

		gotTenantID, gotUserID, err := RegisterTenant(ctx, tenantName, domain, username, email, password)

		assert.NoError(t, err)
		assert.Equal(t, tenantID, gotTenantID)
		assert.Equal(t, userID, gotUserID)

		mockTenantRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Create Tenant Error", func(t *testing.T) {
		tenantName := "Test Tenant 2"
		domain := "test2.example.com"
		username := "admin2"
		email := "admin2@test.example.com"
		password := "password123"

		mockTenantRepo.On("CreateTenant", ctx, mock.Anything).Return(int64(0), errors.New("db error")).Once()

		gotTenantID, gotUserID, err := RegisterTenant(ctx, tenantName, domain, username, email, password)

		assert.Error(t, err)
		assert.Equal(t, "db error", err.Error())
		assert.Equal(t, int64(0), gotTenantID)
		assert.Equal(t, int64(0), gotUserID)

		mockTenantRepo.AssertExpectations(t)
		// mockUserRepo is not expected to be called
	})

	t.Run("Register User Error", func(t *testing.T) {
		tenantName := "Test Tenant 3"
		domain := "test3.example.com"
		username := "admin3"
		email := "admin3@test.example.com"
		password := "password123"

		var tenantID int64 = 1

		mockTenantRepo.On("CreateTenant", ctx, mock.Anything).Return(tenantID, nil).Once()
		mockUserRepo.On("CreateUser", ctx, mock.Anything).Return(int64(0), errors.New("user creation error")).Once()

		gotTenantID, gotUserID, err := RegisterTenant(ctx, tenantName, domain, username, email, password)

		assert.Error(t, err)
		assert.Equal(t, "user creation error", err.Error())
		assert.Equal(t, tenantID, gotTenantID)
		assert.Equal(t, int64(0), gotUserID)

		mockTenantRepo.AssertExpectations(t)
		mockUserRepo.AssertExpectations(t)
	})
}
