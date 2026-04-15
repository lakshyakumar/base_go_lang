package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateRoles, downCreateRoles)
}

func upCreateRoles(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604151000 *******************************")

	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS roles (
			id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
			slug        VARCHAR(64)  NOT NULL,
			name        VARCHAR(100) NOT NULL,
			description TEXT,
			is_system   BOOLEAN      NOT NULL DEFAULT FALSE,
			enabled     BOOLEAN      NOT NULL DEFAULT TRUE,
			created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_roles_slug    ON roles (slug)`,
		`CREATE INDEX        IF NOT EXISTS idx_roles_enabled ON roles (enabled)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604151000 completed *******************************")
	return nil
}

func downCreateRoles(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604151000 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_roles_enabled`,
		`DROP INDEX IF EXISTS idx_roles_slug`,
		`DROP TABLE IF EXISTS roles`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604151000 completed *******************************")
	return nil
}
