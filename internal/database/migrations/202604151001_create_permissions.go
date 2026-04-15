package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreatePermissions, downCreatePermissions)
}

func upCreatePermissions(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604151001 *******************************")

	// resource is a plain string (not an enum) so that future project-scoped
	// permissions like "project:<uuid>:read" or "project:*:read" fit without a
	// schema change.
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS permissions (
			id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
			resource    VARCHAR(100) NOT NULL,
			action      VARCHAR(50)  NOT NULL,
			description TEXT,
			created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			UNIQUE (resource, action)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_permissions_resource ON permissions (resource)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604151001 completed *******************************")
	return nil
}

func downCreatePermissions(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604151001 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_permissions_resource`,
		`DROP TABLE IF EXISTS permissions`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604151001 completed *******************************")
	return nil
}
