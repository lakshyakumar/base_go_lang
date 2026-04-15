package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateUsers, downCreateUsers)
}

func upCreateUsers(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604142000 *******************************")

	// Schema notes:
	//   - No role/user_type column. Multi-role assignment lives in user_roles
	//     (see migration 202604151003); user type (merchant/admin/user) is
	//     subsumed by the role system.
	//   - No timezone / country column. Product is India-only at this stage;
	//     country is implicit. Phone E.164 ("+91…") already encodes the
	//     country code so no information is lost. Add a `country` column when
	//     the product expands beyond one region.
	//   - phone is stored in E.164 format (e.g. "+14155551234"). VARCHAR(20)
	//     leaves headroom on the 15-digit ITU max plus the leading "+".
	for _, stmt := range []string{
		`DO $$ BEGIN
			CREATE TYPE user_status AS ENUM ('active', 'inactive', 'deleted');
		EXCEPTION WHEN duplicate_object THEN NULL; END $$`,
		`DO $$ BEGIN
			CREATE TYPE email_status AS ENUM ('verified', 'unverified');
		EXCEPTION WHEN duplicate_object THEN NULL; END $$`,
		`CREATE TABLE IF NOT EXISTS users (
			id                    UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
			first_name            VARCHAR(100) NOT NULL,
			last_name             VARCHAR(100) NOT NULL,
			email                 VARCHAR(255) NOT NULL,
			password_hash         TEXT         NOT NULL,
			status                user_status  NOT NULL DEFAULT 'active',
			email_status          email_status NOT NULL DEFAULT 'unverified',
			phone                 VARCHAR(20),
			phone_verified        BOOLEAN      NOT NULL DEFAULT FALSE,
			last_login_at         TIMESTAMPTZ,
			failed_login_attempts INTEGER      NOT NULL DEFAULT 0,
			locked_until          TIMESTAMPTZ,
			metadata              JSONB,
			deleted_at            TIMESTAMPTZ,
			created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email      ON users (email) WHERE deleted_at IS NULL`,
		`CREATE INDEX        IF NOT EXISTS idx_users_status     ON users (status)`,
		`CREATE INDEX        IF NOT EXISTS idx_users_deleted_at ON users (deleted_at)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604142000 completed *******************************")
	return nil
}

func downCreateUsers(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604142000 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_users_deleted_at`,
		`DROP INDEX IF EXISTS idx_users_status`,
		`DROP INDEX IF EXISTS idx_users_email`,
		`DROP TABLE IF EXISTS users`,
		`DROP TYPE  IF EXISTS email_status`,
		`DROP TYPE  IF EXISTS user_status`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604142000 completed *******************************")
	return nil
}
