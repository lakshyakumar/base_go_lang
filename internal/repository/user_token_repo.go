package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the user_token domain.
var (
	ErrUserTokenNotFound = errors.New("user token not found")
	ErrUserTokenExpired  = errors.New("user token expired")
	ErrUserTokenUsed     = errors.New("user token already used")
)

// UserTokenRepo defines data-access operations for one-shot tokens
// (email verification, password reset, 2FA OTP).
type UserTokenRepo interface {
	// CreateUserToken inserts a new user_token row.
	CreateUserToken(ctx context.Context, token *models.UserToken) error

	// GetUserTokenByHash returns the token matching the SHA-256 hex digest.
	// Returns ErrUserTokenNotFound when absent.
	GetUserTokenByHash(ctx context.Context, hash string) (*models.UserToken, error)

	// MarkUserTokenUsed sets used_at = NOW() for the given token ID.
	MarkUserTokenUsed(ctx context.Context, id uuid.UUID) error

	// DeleteExpiredUserTokens removes tokens whose expires_at is in the past.
	DeleteExpiredUserTokens(ctx context.Context) error
}
