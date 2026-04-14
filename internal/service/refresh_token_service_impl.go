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

type refreshTokenServiceImpl struct {
	repo repository.RefreshTokenRepo
}

// NewRefreshTokenService returns a RefreshTokenService backed by the given repository.
func NewRefreshTokenService(repo repository.RefreshTokenRepo) RefreshTokenService {
	return &refreshTokenServiceImpl{repo: repo}
}

// Name satisfies InitializableService.
func (s *refreshTokenServiceImpl) Name() string { return REFRESH_TOKEN_SERVICE }

// Init satisfies InitializableService. No cross-service dependencies.
func (s *refreshTokenServiceImpl) Init(_ *ServiceRegistry) {}

func (s *refreshTokenServiceImpl) CreateRefreshToken(
	ctx context.Context,
	userID uuid.UUID,
	expiryMinutes int,
	userAgent, ipAddress string,
) (string, error) {
	raw, err := token.GenerateRandom(32)
	if err != nil {
		logger.Log.Errorf("refreshTokenServiceImpl -> CreateRefreshToken: random generation failed: %v", err)
		return "", fmt.Errorf("refreshTokenServiceImpl -> CreateRefreshToken: %w", err)
	}

	t := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: token.SHA256Hex(raw),
		ExpiresAt: time.Now().Add(time.Duration(expiryMinutes) * time.Minute),
	}
	if userAgent != "" {
		t.UserAgent = &userAgent
	}
	if ipAddress != "" {
		t.IPAddress = &ipAddress
	}

	if err := s.repo.CreateRefreshToken(ctx, t); err != nil {
		logger.Log.Errorf("refreshTokenServiceImpl -> CreateRefreshToken: store failed: %v", err)
		return "", fmt.Errorf("refreshTokenServiceImpl -> CreateRefreshToken: %w", err)
	}

	logger.Log.Debugf("refreshTokenServiceImpl -> CreateRefreshToken: token created for user %s", userID)
	return raw, nil
}

func (s *refreshTokenServiceImpl) GetByRawToken(ctx context.Context, rawToken string) (*models.RefreshToken, error) {
	hash := token.SHA256Hex(rawToken)
	t, err := s.repo.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		if errors.Is(err, repository.ErrRefreshTokenNotFound) {
			return nil, repository.ErrRefreshTokenNotFound
		}
		logger.Log.Errorf("refreshTokenServiceImpl -> GetByRawToken: %v", err)
		return nil, fmt.Errorf("refreshTokenServiceImpl -> GetByRawToken: %w", err)
	}
	if t.RevokedAt != nil {
		return nil, repository.ErrRefreshTokenRevoked
	}
	if time.Now().After(t.ExpiresAt) {
		return nil, repository.ErrRefreshTokenExpired
	}
	return t, nil
}

func (s *refreshTokenServiceImpl) RevokeToken(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.RevokeRefreshToken(ctx, id); err != nil {
		logger.Log.Errorf("refreshTokenServiceImpl -> RevokeToken: %v", err)
		return fmt.Errorf("refreshTokenServiceImpl -> RevokeToken: %w", err)
	}
	logger.Log.Infof("refreshTokenServiceImpl -> RevokeToken: token %s revoked", id)
	return nil
}

func (s *refreshTokenServiceImpl) RevokeAllUserTokens(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.RevokeAllUserRefreshTokens(ctx, userID); err != nil {
		logger.Log.Errorf("refreshTokenServiceImpl -> RevokeAllUserTokens: %v", err)
		return fmt.Errorf("refreshTokenServiceImpl -> RevokeAllUserTokens: %w", err)
	}
	logger.Log.Infof("refreshTokenServiceImpl -> RevokeAllUserTokens: all tokens revoked for user %s", userID)
	return nil
}
