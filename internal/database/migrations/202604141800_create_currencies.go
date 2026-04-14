package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateCurrencies, downCreateCurrencies)
}

func upCreateCurrencies(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604141800 *******************************")

	for _, stmt := range []string{
		`DO $$ BEGIN
			CREATE TYPE currency_type AS ENUM ('fiat', 'crypto', 'token');
		EXCEPTION WHEN duplicate_object THEN NULL; END $$`,
		`CREATE TABLE IF NOT EXISTS currencies (
			id          UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
			code        VARCHAR(10)   NOT NULL,
			name        VARCHAR(255)  NOT NULL,
			type        currency_type NOT NULL DEFAULT 'crypto',
			network     VARCHAR(50),
			is_testnet  BOOLEAN       NOT NULL DEFAULT FALSE,
			decimals    INTEGER       NOT NULL,
			logo_url    VARCHAR(500),
			created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()
		)`,
		// Unique per code+network+testnet — same token exists on multiple chains.
		// COALESCE handles fiat rows where network is NULL.
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_currencies_code_network
			ON currencies (code, COALESCE(network, ''), is_testnet)`,
		`CREATE INDEX IF NOT EXISTS idx_currencies_network    ON currencies (network)`,
		`CREATE INDEX IF NOT EXISTS idx_currencies_is_testnet ON currencies (is_testnet)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604141800 completed *******************************")
	return nil
}

func downCreateCurrencies(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604141800 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_currencies_is_testnet`,
		`DROP INDEX IF EXISTS idx_currencies_network`,
		`DROP INDEX IF EXISTS idx_currencies_code_network`,
		`DROP TABLE IF EXISTS currencies`,
		`DROP TYPE  IF EXISTS currency_type`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604141800 completed *******************************")
	return nil
}
