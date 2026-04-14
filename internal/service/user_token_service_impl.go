package service

import (
	"context"
	"errors"
	"fmt"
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

	t := &models.UserToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: token.SHA256Hex(raw),
		TokenType: tokenType,
		ExpiresAt: time.Now().Add(time.Duration(expiryMinutes) * time.Minute),
	}

	if err := s.repo.CreateUserToken(ctx, t); err != nil {
		logger.Log.Errorf("userTokenServiceImpl -> CreateToken: store failed: %v", err)
		return "", fmt.Errorf("userTokenServiceImpl -> CreateToken: %w", err)
	}

	// TODO: deliver raw token via email — mailing service pending.
	logger.Log.Infof("userTokenServiceImpl -> CreateToken: token type=%s created for user %s", tokenType, userID)
	return raw, nil
}

func (s *userTokenServiceImpl) RedeemToken(ctx context.Context, rawToken string) (*models.UserToken, error) {
	hash := token.SHA256Hex(rawToken)
	t, err := s.repo.GetUserTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrUserTokenNotFound) {
			return nil, repository.ErrUserTokenNotFound
		}
		logger.Log.Errorf("userTokenServiceImpl -> RedeemToken: lookup failed: %v", err)
		return nil, fmt.Errorf("userTokenServiceImpl -> RedeemToken: %w", err)
	}

	if t.UsedAt != nil {
		return nil, repository.ErrUserTokenUsed
	}
	if time.Now().After(t.ExpiresAt) {
		return nil, repository.ErrUserTokenExpired
	}

	if err := s.repo.MarkUserTokenUsed(ctx, t.ID); err != nil {
		logger.Log.Errorf("userTokenServiceImpl -> RedeemToken: mark used failed: %v", err)
		return nil, fmt.Errorf("userTokenServiceImpl -> RedeemToken: %w", err)
	}

	logger.Log.Infof("userTokenServiceImpl -> RedeemToken: token %s redeemed for user %s", t.ID, t.UserID)
	return t, nil
}
