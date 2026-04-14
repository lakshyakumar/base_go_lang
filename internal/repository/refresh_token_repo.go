package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the refresh_token domain.
var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
	ErrRefreshTokenRevoked  = errors.New("refresh token revoked")
	ErrRefreshTokenExpired  = errors.New("refresh token expired")
)

// RefreshTokenRepo defines data-access operations for long-lived session tokens.
type RefreshTokenRepo interface {
	// CreateRefreshToken inserts a new refresh_token row.
	CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error

	// GetRefreshTokenByHash returns the token matching the SHA-256 hex digest.
	// Returns ErrRefreshTokenNotFound when absent.
	GetRefreshTokenByHash(ctx context.Context, hash string) (*models.RefreshToken, error)

	// RevokeRefreshToken sets revoked_at = NOW() for the given token ID.
	RevokeRefreshToken(ctx context.Context, id uuid.UUID) error

	// RevokeAllUserRefreshTokens revokes every active refresh token for a user.
	RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error

	// DeleteExpiredRefreshTokens removes tokens whose expires_at is in the past.
	DeleteExpiredRefreshTokens(ctx context.Context) error
}
