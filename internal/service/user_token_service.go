package service

import (
	"context"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// UserTokenService manages one-shot tokens (email verification, password reset, 2FA OTP).
type UserTokenService interface {
	// CreateToken generates a cryptographically random token, stores its hash,
	// and returns the raw token for delivery.
	// TODO: deliver token via email — mailing service pending.
	CreateToken(ctx context.Context, userID uuid.UUID, tokenType string, expiryMinutes int) (rawToken string, err error)

	// RedeemToken validates and marks the token as used.
	// Returns the associated UserToken on success.
	// Returns ErrUserTokenNotFound, ErrUserTokenExpired, or ErrUserTokenUsed on failure.
	RedeemToken(ctx context.Context, rawToken string) (*models.UserToken, error)
}
