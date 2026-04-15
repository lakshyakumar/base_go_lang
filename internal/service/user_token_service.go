package service

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Token types stored in user_tokens.token_type. Keep in sync with the DB enum.
const (
	TokenTypeEmailVerification = "email_verification"
	TokenTypePasswordReset     = "password_reset"
	TokenTypeTwoFAOTP          = "two_fa_otp"
)

// Sentinel errors returned by UserTokenService.
var (
	// ErrTokenInvalid covers all "this token cannot be used" cases:
	// not found, wrong type, expired, already used.
	ErrTokenInvalid = errors.New("token is invalid, expired, or already used")
)

// UserTokenService manages one-shot tokens (email verification, password reset, 2FA OTP).
type UserTokenService interface {
	// CreateToken generates a 32-byte random hex token, stores its hash,
	// and returns the raw token for delivery via email.
	CreateToken(ctx context.Context, userID uuid.UUID, tokenType string, expiryMinutes int) (rawToken string, err error)

	// CreateOTP generates a 6-digit numeric OTP, stores its hash, and returns the raw OTP.
	CreateOTP(ctx context.Context, userID uuid.UUID, tokenType string, expiryMinutes int) (otp string, err error)

	// ValidateToken checks the token is valid and matches the expected type.
	// Does NOT consume the token. Returns ErrTokenInvalid on any failure.
	ValidateToken(ctx context.Context, rawToken, expectedType string) (*models.UserToken, error)

	// RedeemToken validates the token, checks the type matches, and marks it used.
	// Returns ErrTokenInvalid on any failure.
	RedeemToken(ctx context.Context, rawToken, expectedType string) (*models.UserToken, error)
}
