package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/base_go_lang/backend/pkg/utils/token"
	"github.com/google/uuid"
)

type userTokenServiceImpl struct {
	repo repository.UserTokenRepo
}

// NewUserTokenService returns a UserTokenService backed by the given repository.
func NewUserTokenService(repo repository.UserTokenRepo) UserTokenService {
	return &userTokenServiceImpl{repo: repo}
}

// Name satisfies InitializableService.
func (s *userTokenServiceImpl) Name() string { return USER_TOKEN_SERVICE }

// Init satisfies InitializableService. No cross-service dependencies.
func (s *userTokenServiceImpl) Init(_ *ServiceRegistry) {}

func (s *userTokenServiceImpl) CreateToken(ctx context.Context, userID uuid.UUID, tokenType string, expiryMinutes int) (string, error) {
	raw, err := token.GenerateRandom(32)
	if err != nil {
		logger.Log.Errorf("userTokenServiceImpl -> CreateToken: random generation failed: %v", err)
		return "", fmt.Errorf("userTokenServiceImpl -> CreateToken: %w", err)
	}
	if err := s.persist(ctx, userID, raw, tokenType, expiryMinutes); err != nil {
		return "", err
	}
	logger.Log.Infof("userTokenServiceImpl -> CreateToken: token type=%s created for user %s", tokenType, userID)
	return raw, nil
}

func (s *userTokenServiceImpl) CreateOTP(ctx context.Context, userID uuid.UUID, tokenType string, expiryMinutes int) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", fmt.Errorf("userTokenServiceImpl -> CreateOTP: %w", err)
	}
	otp := fmt.Sprintf("%06d", n.Int64())
	if err := s.persist(ctx, userID, otp, tokenType, expiryMinutes); err != nil {
		return "", err
	}
	logger.Log.Infof("userTokenServiceImpl -> CreateOTP: OTP type=%s created for user %s", tokenType, userID)
	return otp, nil
}

func (s *userTokenServiceImpl) ValidateToken(ctx context.Context, rawToken, expectedType string) (*models.UserToken, error) {
	t, err := s.lookup(ctx, rawToken, expectedType)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (s *userTokenServiceImpl) RedeemToken(ctx context.Context, rawToken, expectedType string) (*models.UserToken, error) {
	t, err := s.lookup(ctx, rawToken, expectedType)
	if err != nil {
		return nil, err
	}
	if err := s.repo.MarkUserTokenUsed(ctx, t.ID); err != nil {
		logger.Log.Errorf("userTokenServiceImpl -> RedeemToken: mark used failed: %v", err)
		return nil, fmt.Errorf("userTokenServiceImpl -> RedeemToken: %w", err)
	}
	logger.Log.Infof("userTokenServiceImpl -> RedeemToken: token %s redeemed for user %s", t.ID, t.UserID)
	return t, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func (s *userTokenServiceImpl) persist(ctx context.Context, userID uuid.UUID, raw, tokenType string, expiryMinutes int) error {
	t := &models.UserToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: token.SHA256Hex(raw),
		TokenType: tokenType,
		ExpiresAt: time.Now().Add(time.Duration(expiryMinutes) * time.Minute),
	}
	if err := s.repo.CreateUserToken(ctx, t); err != nil {
		logger.Log.Errorf("userTokenServiceImpl -> persist: %v", err)
		return fmt.Errorf("userTokenServiceImpl -> persist: %w", err)
	}
	return nil
}

func (s *userTokenServiceImpl) lookup(ctx context.Context, rawToken, expectedType string) (*models.UserToken, error) {
	hash := token.SHA256Hex(rawToken)
	t, err := s.repo.GetUserTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrUserTokenNotFound) {
			return nil, ErrTokenInvalid
		}
		logger.Log.Errorf("userTokenServiceImpl -> lookup: %v", err)
		return nil, fmt.Errorf("userTokenServiceImpl -> lookup: %w", err)
	}
	if t.TokenType != expectedType {
		return nil, ErrTokenInvalid
	}
	if t.UsedAt != nil {
		return nil, ErrTokenInvalid
	}
	if time.Now().After(t.ExpiresAt) {
		return nil, ErrTokenInvalid
	}
	return t, nil
}
