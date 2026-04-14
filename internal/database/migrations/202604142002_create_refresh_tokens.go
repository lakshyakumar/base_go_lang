package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateRefreshTokens, downCreateRefreshTokens)
}

func upCreateRefreshTokens(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604142002 *******************************")

	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS refresh_tokens (
			id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id     UUID        NOT NULL REFERENCES users (id),
			token_hash  TEXT        NOT NULL,
			expires_at  TIMESTAMPTZ NOT NULL,
			revoked_at  TIMESTAMPTZ,
			user_agent  TEXT,
			ip_address  INET,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens (token_hash)`,
		`CREATE INDEX        IF NOT EXISTS idx_refresh_tokens_user_id    ON refresh_tokens (user_id)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604142002 completed *******************************")
	return nil
}

func downCreateRefreshTokens(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604142002 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_refresh_tokens_user_id`,
		`DROP INDEX IF EXISTS idx_refresh_tokens_token_hash`,
		`DROP TABLE IF EXISTS refresh_tokens`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604142002 completed *******************************")
	return nil
}
