package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateUserTokens, downCreateUserTokens)
}

func upCreateUserTokens(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604142001 *******************************")

	for _, stmt := range []string{
		`DO $$ BEGIN
			CREATE TYPE token_type AS ENUM ('email_verification', 'password_reset', 'two_fa_otp');
		EXCEPTION WHEN duplicate_object THEN NULL; END $$`,
		`CREATE TABLE IF NOT EXISTS user_tokens (
			id          UUID       PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id     UUID       NOT NULL REFERENCES users (id),
			token_hash  TEXT       NOT NULL,
			token_type  token_type NOT NULL,
			expires_at  TIMESTAMPTZ NOT NULL,
			used_at     TIMESTAMPTZ,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_user_tokens_token_hash ON user_tokens (token_hash)`,
		`CREATE INDEX        IF NOT EXISTS idx_user_tokens_user_id    ON user_tokens (user_id)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604142001 completed *******************************")
	return nil
}

func downCreateUserTokens(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604142001 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_user_tokens_user_id`,
		`DROP INDEX IF EXISTS idx_user_tokens_token_hash`,
		`DROP TABLE IF EXISTS user_tokens`,
		`DROP TYPE  IF EXISTS token_type`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604142001 completed *******************************")
	return nil
}
