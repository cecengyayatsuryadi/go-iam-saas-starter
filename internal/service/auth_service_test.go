package service

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"iam/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

func setupTest() (*MockUserRepository, *MockTenantRepository) {
	mockUserRepo := new(MockUserRepository)
	mockTenantRepo := new(MockTenantRepository)
	
	// Inject mocks
	userRepo = mockUserRepo
	tenantRepo = mockTenantRepo

	os.Setenv("JWT_SECRET", "test_secret_key")

	return mockUserRepo, mockTenantRepo
}

func TestRegister(t *testing.T) {
	mockUserRepo, _ := setupTest()
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		username := "testuser"
		email := "test@example.com"
		password := "password123"
		var tenantID int64 = 1

		mockUserRepo.On("CreateUser", ctx, mock.MatchedBy(func(u *model.User) bool {
			return u.Username == username && u.Email == email && *u.TenantID == tenantID
		})).Return(int64(1), nil).Once()

		id, err := Register(ctx, username, email, password, tenantID)

		assert.NoError(t, err)
		assert.Equal(t, int64(1), id)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Repository Error", func(t *testing.T) {
		username := "testuser2"
		email := "test2@example.com"
		password := "password123"
		var tenantID int64 = 1

		mockUserRepo.On("CreateUser", ctx, mock.Anything).Return(int64(0), errors.New("db error")).Once()

		id, err := Register(ctx, username, email, password, tenantID)

		assert.Error(t, err)
		assert.Equal(t, int64(0), id)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestLogin(t *testing.T) {
	mockUserRepo, _ := setupTest()
	ctx := context.Background()
	var tenantID int64 = 1

	t.Run("Success", func(t *testing.T) {
		email := "test@example.com"
		password := "password123"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		
		user := &model.User{
			ID:           1,
			Email:        email,
			PasswordHash: string(hashedPassword),
			TenantID:     &tenantID,
		}

		mockUserRepo.On("GetUserByEmail", ctx, email).Return(user, nil).Once()
		mockUserRepo.On("CreateRefreshToken", ctx, user.ID, mock.Anything, mock.Anything).Return(nil).Once()

		resp, err := Login(ctx, email, password)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("User Not Found", func(t *testing.T) {
		email := "unknown@example.com"
		password := "password123"

		mockUserRepo.On("GetUserByEmail", ctx, email).Return(nil, errors.New("not found")).Once()

		resp, err := Login(ctx, email, password)

		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
		assert.Nil(t, resp)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Invalid Password", func(t *testing.T) {
		email := "test@example.com"
		password := "wrongpassword"
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		
		user := &model.User{
			ID:           1,
			Email:        email,
			PasswordHash: string(hashedPassword),
			TenantID:     &tenantID,
		}

		mockUserRepo.On("GetUserByEmail", ctx, email).Return(user, nil).Once()

		resp, err := Login(ctx, email, password)

		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
		assert.Nil(t, resp)
		mockUserRepo.AssertExpectations(t)
	})
}

func TestRefreshToken(t *testing.T) {
	mockUserRepo, _ := setupTest()
	ctx := context.Background()
	var tenantID int64 = 1

	t.Run("Success", func(t *testing.T) {
		refreshToken := "valid_refresh_token"
		userID := int64(1)
		expiresAt := time.Now().Add(1 * time.Hour)

		user := &model.User{
			ID:       userID,
			TenantID: &tenantID,
		}

		mockUserRepo.On("GetRefreshToken", ctx, refreshToken).Return(userID, expiresAt, nil).Once()
		mockUserRepo.On("DeleteRefreshToken", ctx, refreshToken).Return(nil).Once()
		mockUserRepo.On("GetUserByID", ctx, userID).Return(user, nil).Once()
		mockUserRepo.On("CreateRefreshToken", ctx, userID, mock.Anything, mock.Anything).Return(nil).Once()

		resp, err := RefreshToken(ctx, refreshToken)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.NotEmpty(t, resp.AccessToken)
		assert.NotEmpty(t, resp.RefreshToken)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Invalid Token", func(t *testing.T) {
		refreshToken := "invalid_token"

		mockUserRepo.On("GetRefreshToken", ctx, refreshToken).Return(int64(0), time.Time{}, errors.New("not found")).Once()

		resp, err := RefreshToken(ctx, refreshToken)

		assert.Error(t, err)
		assert.Equal(t, "invalid refresh token", err.Error())
		assert.Nil(t, resp)
		mockUserRepo.AssertExpectations(t)
	})

	t.Run("Expired Token", func(t *testing.T) {
		refreshToken := "expired_token"
		userID := int64(1)
		expiresAt := time.Now().Add(-1 * time.Hour)

		mockUserRepo.On("GetRefreshToken", ctx, refreshToken).Return(userID, expiresAt, nil).Once()
		mockUserRepo.On("DeleteRefreshToken", ctx, refreshToken).Return(nil).Once()

		resp, err := RefreshToken(ctx, refreshToken)

		assert.Error(t, err)
		assert.Equal(t, "refresh token expired", err.Error())
		assert.Nil(t, resp)
		mockUserRepo.AssertExpectations(t)
	})
}
