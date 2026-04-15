package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateUserRoles, downCreateUserRoles)
}

func upCreateUserRoles(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604151003 *******************************")

	// assigned_by is nullable so system-initiated assignments (e.g. default "user"
	// role assigned on signup) can be recorded without pointing at a real actor.
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS user_roles (
			id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id     UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role_id     UUID        NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
			assigned_by UUID                 REFERENCES users(id) ON DELETE SET NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (user_id, role_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles (user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles (role_id)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604151003 completed *******************************")
	return nil
}

func downCreateUserRoles(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604151003 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_user_roles_role_id`,
		`DROP INDEX IF EXISTS idx_user_roles_user_id`,
		`DROP TABLE IF EXISTS user_roles`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604151003 completed *******************************")
	return nil
}
