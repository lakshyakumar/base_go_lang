package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/utils/token"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newUserTokenService(repo *fakeUserTokenRepo) service.UserTokenService {
	return service.NewUserTokenService(repo)
}

func TestUserTokenService_CreateToken_Success(t *testing.T) {
	svc := newUserTokenService(&fakeUserTokenRepo{})

	raw, err := svc.CreateToken(context.Background(), uuid.New(), service.TokenTypePasswordReset, 30)

	require.NoError(t, err)
	assert.NotEmpty(t, raw)
}

func TestUserTokenService_CreateToken_RepoError(t *testing.T) {
	svc := newUserTokenService(&fakeUserTokenRepo{createErr: assert.AnError})

	_, err := svc.CreateToken(context.Background(), uuid.New(), service.TokenTypePasswordReset, 30)

	require.Error(t, err)
}

func TestUserTokenService_CreateOTP_Success(t *testing.T) {
	svc := newUserTokenService(&fakeUserTokenRepo{})

	otp, err := svc.CreateOTP(context.Background(), uuid.New(), service.TokenTypeTwoFAOTP, 5)

	require.NoError(t, err)
	assert.Len(t, otp, 6)
}

func TestUserTokenService_RedeemToken_Success(t *testing.T) {
	raw := "raw-token"
	tok := &models.UserToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		TokenHash: token.SHA256Hex(raw),
		TokenType: service.TokenTypePasswordReset,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	svc := newUserTokenService(&fakeUserTokenRepo{token: tok})

	got, err := svc.RedeemToken(context.Background(), raw, service.TokenTypePasswordReset)

	require.NoError(t, err)
	assert.Equal(t, tok.ID, got.ID)
}

func TestUserTokenService_RedeemToken_NotFound(t *testing.T) {
	svc := newUserTokenService(&fakeUserTokenRepo{getErr: repository.ErrUserTokenNotFound})

	_, err := svc.RedeemToken(context.Background(), "bogus", service.TokenTypePasswordReset)

	require.ErrorIs(t, err, service.ErrTokenInvalid)
}

func TestUserTokenService_RedeemToken_WrongType(t *testing.T) {
	raw := "raw-token"
	tok := &models.UserToken{
		ID:        uuid.New(),
		TokenHash: token.SHA256Hex(raw),
		TokenType: service.TokenTypeEmailVerification,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	svc := newUserTokenService(&fakeUserTokenRepo{token: tok})

	_, err := svc.RedeemToken(context.Background(), raw, service.TokenTypePasswordReset)

	require.ErrorIs(t, err, service.ErrTokenInvalid)
}

func TestUserTokenService_RedeemToken_Expired(t *testing.T) {
	raw := "raw-token"
	tok := &models.UserToken{
		ID:        uuid.New(),
		TokenHash: token.SHA256Hex(raw),
		TokenType: service.TokenTypePasswordReset,
		ExpiresAt: time.Now().Add(-time.Hour),
	}
	svc := newUserTokenService(&fakeUserTokenRepo{token: tok})

	_, err := svc.RedeemToken(context.Background(), raw, service.TokenTypePasswordReset)

	require.ErrorIs(t, err, service.ErrTokenInvalid)
}

func TestUserTokenService_RedeemToken_AlreadyUsed(t *testing.T) {
	raw := "raw-token"
	usedAt := time.Now().Add(-time.Minute)
	tok := &models.UserToken{
		ID:        uuid.New(),
		TokenHash: token.SHA256Hex(raw),
		TokenType: service.TokenTypePasswordReset,
		ExpiresAt: time.Now().Add(time.Hour),
		UsedAt:    &usedAt,
	}
	svc := newUserTokenService(&fakeUserTokenRepo{token: tok})

	_, err := svc.RedeemToken(context.Background(), raw, service.TokenTypePasswordReset)

	require.ErrorIs(t, err, service.ErrTokenInvalid)
}

func TestUserTokenService_ValidateToken_Success(t *testing.T) {
	raw := "raw-token"
	tok := &models.UserToken{
		ID:        uuid.New(),
		TokenHash: token.SHA256Hex(raw),
		TokenType: service.TokenTypePasswordReset,
		ExpiresAt: time.Now().Add(time.Hour),
	}
	svc := newUserTokenService(&fakeUserTokenRepo{token: tok})

	got, err := svc.ValidateToken(context.Background(), raw, service.TokenTypePasswordReset)

	require.NoError(t, err)
	assert.Equal(t, tok.ID, got.ID)
}

func TestUserTokenService_ValidateToken_Invalid(t *testing.T) {
	svc := newUserTokenService(&fakeUserTokenRepo{getErr: repository.ErrUserTokenNotFound})

	_, err := svc.ValidateToken(context.Background(), "bogus", service.TokenTypePasswordReset)

	require.ErrorIs(t, err, service.ErrTokenInvalid)
}
