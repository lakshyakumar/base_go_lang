package service

import (
	"context"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// RefreshTokenService manages long-lived, revocable session tokens.
type RefreshTokenService interface {
	// CreateRefreshToken generates a random opaque token, stores its hash,
	// and returns the raw token for delivery as an HttpOnly cookie.
	CreateRefreshToken(ctx context.Context, userID uuid.UUID, expiryMinutes int, userAgent, ipAddress string) (rawToken string, err error)

	// GetByRawToken hashes the presented token and looks up the record.
	// Returns ErrRefreshTokenNotFound, ErrRefreshTokenRevoked, or ErrRefreshTokenExpired.
	GetByRawToken(ctx context.Context, rawToken string) (*models.RefreshToken, error)

	// RevokeToken sets revoked_at for the given token ID.
	RevokeToken(ctx context.Context, id uuid.UUID) error

	// RevokeAllUserTokens revokes every active refresh token for a user (logout all devices).
	RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error
}
