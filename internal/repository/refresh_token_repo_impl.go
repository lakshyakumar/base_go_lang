package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type refreshTokenRepoImpl struct {
	db *pgxpool.Pool
}

// NewRefreshTokenRepo returns a RefreshTokenRepo backed by the given connection pool.
func NewRefreshTokenRepo(db *pgxpool.Pool) RefreshTokenRepo {
	return &refreshTokenRepoImpl{db: db}
}

func (r *refreshTokenRepoImpl) CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, user_agent, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
	`, token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.UserAgent, token.IPAddress)
	if err != nil {
		logger.Log.Errorf("refreshTokenRepoImpl -> CreateRefreshToken: %v", err)
		return fmt.Errorf("refreshTokenRepoImpl -> CreateRefreshToken: %w", err)
	}
	return nil
}

func (r *refreshTokenRepoImpl) GetRefreshTokenByHash(ctx context.Context, hash string) (*models.RefreshToken, error) {
	var t models.RefreshToken
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, token_hash, expires_at, revoked_at, user_agent, ip_address, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`, hash).Scan(
		&t.ID, &t.UserID, &t.TokenHash,
		&t.ExpiresAt, &t.RevokedAt, &t.UserAgent, &t.IPAddress, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRefreshTokenNotFound
		}
		logger.Log.Errorf("refreshTokenRepoImpl -> GetRefreshTokenByHash: %v", err)
		return nil, fmt.Errorf("refreshTokenRepoImpl -> GetRefreshTokenByHash: %w", err)
	}
	return &t, nil
}

func (r *refreshTokenRepoImpl) RevokeRefreshToken(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		"UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1", id)
	if err != nil {
		logger.Log.Errorf("refreshTokenRepoImpl -> RevokeRefreshToken: %v", err)
		return fmt.Errorf("refreshTokenRepoImpl -> RevokeRefreshToken: %w", err)
	}
	return nil
}

func (r *refreshTokenRepoImpl) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID)
	if err != nil {
		logger.Log.Errorf("refreshTokenRepoImpl -> RevokeAllUserRefreshTokens: %v", err)
		return fmt.Errorf("refreshTokenRepoImpl -> RevokeAllUserRefreshTokens: %w", err)
	}
	return nil
}

func (r *refreshTokenRepoImpl) DeleteExpiredRefreshTokens(ctx context.Context) error {
	_, err := r.db.Exec(ctx,
		"DELETE FROM refresh_tokens WHERE expires_at < NOW()")
	if err != nil {
		logger.Log.Errorf("refreshTokenRepoImpl -> DeleteExpiredRefreshTokens: %v", err)
		return fmt.Errorf("refreshTokenRepoImpl -> DeleteExpiredRefreshTokens: %w", err)
	}
	return nil
}
