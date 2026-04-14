package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateAppConfigs, downCreateAppConfigs)
}

func upCreateAppConfigs(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604141801 *******************************")
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS app_configs (
			id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
			key         VARCHAR(255) NOT NULL UNIQUE,
			value       TEXT         NOT NULL,
			description TEXT         NOT NULL DEFAULT '',
			created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return err
	}
	logger.Log.Info("************************** Migration 202604141801 completed *******************************")
	return nil
}

func downCreateAppConfigs(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604141801 *******************************")
	if _, err := tx.ExecContext(ctx, `DROP TABLE IF EXISTS app_configs`); err != nil {
		return err
	}
	logger.Log.Info("************************** Rollback 202604141801 completed *******************************")
	return nil
}
