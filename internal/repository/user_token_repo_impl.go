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

type userTokenRepoImpl struct {
	db *pgxpool.Pool
}

// NewUserTokenRepo returns a UserTokenRepo backed by the given connection pool.
func NewUserTokenRepo(db *pgxpool.Pool) UserTokenRepo {
	return &userTokenRepoImpl{db: db}
}

func (r *userTokenRepoImpl) CreateUserToken(ctx context.Context, token *models.UserToken) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_tokens (id, user_id, token_hash, token_type, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`, token.ID, token.UserID, token.TokenHash, token.TokenType, token.ExpiresAt)
	if err != nil {
		logger.Log.Errorf("userTokenRepoImpl -> CreateUserToken: %v", err)
		return fmt.Errorf("userTokenRepoImpl -> CreateUserToken: %w", err)
	}
	return nil
}

func (r *userTokenRepoImpl) GetUserTokenByHash(ctx context.Context, hash string) (*models.UserToken, error) {
	var t models.UserToken
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, token_hash, token_type, expires_at, used_at, created_at
		FROM user_tokens
		WHERE token_hash = $1
	`, hash).Scan(
		&t.ID, &t.UserID, &t.TokenHash, &t.TokenType,
		&t.ExpiresAt, &t.UsedAt, &t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserTokenNotFound
		}
		logger.Log.Errorf("userTokenRepoImpl -> GetUserTokenByHash: %v", err)
		return nil, fmt.Errorf("userTokenRepoImpl -> GetUserTokenByHash: %w", err)
	}
	return &t, nil
}

func (r *userTokenRepoImpl) MarkUserTokenUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		"UPDATE user_tokens SET used_at = NOW() WHERE id = $1", id)
	if err != nil {
		logger.Log.Errorf("userTokenRepoImpl -> MarkUserTokenUsed: %v", err)
		return fmt.Errorf("userTokenRepoImpl -> MarkUserTokenUsed: %w", err)
	}
	return nil
}

func (r *userTokenRepoImpl) DeleteExpiredUserTokens(ctx context.Context) error {
	_, err := r.db.Exec(ctx,
		"DELETE FROM user_tokens WHERE expires_at < NOW()")
	if err != nil {
		logger.Log.Errorf("userTokenRepoImpl -> DeleteExpiredUserTokens: %v", err)
		return fmt.Errorf("userTokenRepoImpl -> DeleteExpiredUserTokens: %w", err)
	}
	return nil
}
