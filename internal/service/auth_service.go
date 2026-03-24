package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"time"

	"iam/internal/model"
	"iam/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func Register(ctx context.Context, username, email, password string, tenantID int64) (int64, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		TenantID:     &tenantID,
	}

	return repository.CreateUser(ctx, user)
}

func Login(ctx context.Context, email, password string) (*TokenResponse, error) {
	user, err := repository.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return generateTokens(ctx, user.ID, user.TenantID)
}

func RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	userID, expiresAt, err := repository.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	if time.Now().After(expiresAt) {
		repository.DeleteRefreshToken(ctx, refreshToken)
		return nil, errors.New("refresh token expired")
	}

	// Delete old token (rotation)
	repository.DeleteRefreshToken(ctx, refreshToken)

	user, err := repository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return generateTokens(ctx, user.ID, user.TenantID)
}

func generateTokens(ctx context.Context, userID int64, tenantID *int64) (*TokenResponse, error) {
	// Access Token
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	accessTokenClaims := jwt.MapClaims{
		"user_id":   userID,
		"tenant_id": tenantID,
		"exp":       time.Now().Add(time.Minute * 15).Unix(), // 15 minutes
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessTokenClaims)
	signedAccessToken, err := accessToken.SignedString(jwtSecret)
	if err != nil {
		return nil, err
	}

	// Refresh Token
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	refreshToken := hex.EncodeToString(b)
	expiresAt := time.Now().Add(time.Hour * 24 * 7) // 7 days

	err = repository.CreateRefreshToken(ctx, userID, refreshToken, expiresAt)
	if err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  signedAccessToken,
		RefreshToken: refreshToken,
	}, nil
}
