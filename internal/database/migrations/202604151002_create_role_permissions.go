package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateRolePermissions, downCreateRolePermissions)
}

func upCreateRolePermissions(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604151002 *******************************")

	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS role_permissions (
			id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			role_id       UUID        NOT NULL REFERENCES roles(id)       ON DELETE CASCADE,
			permission_id UUID        NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (role_id, permission_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id       ON role_permissions (role_id)`,
		`CREATE INDEX IF NOT EXISTS idx_role_permissions_permission_id ON role_permissions (permission_id)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604151002 completed *******************************")
	return nil
}

func downCreateRolePermissions(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604151002 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_role_permissions_permission_id`,
		`DROP INDEX IF EXISTS idx_role_permissions_role_id`,
		`DROP TABLE IF EXISTS role_permissions`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604151002 completed *******************************")
	return nil
}
