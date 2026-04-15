package migrations

import (
	"context"
	"database/sql"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigrationContext(upCreateActivityLogs, downCreateActivityLogs)
}

// activity_logs is an append-only audit trail of every authenticated
// non-GET request. The repository layer deliberately exposes only Insert and
// read operations — no Update, no Delete — to honour that contract at the
// code boundary. (Row-level DB permission revocation is deferred until we
// introduce a ledger-style per-feature DB user.)
func upCreateActivityLogs(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Running migration 202604151100 *******************************")

	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS activity_logs (
			id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id     UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			request_id  TEXT        NOT NULL,
			method      VARCHAR(10) NOT NULL,
			path        TEXT        NOT NULL,
			status_code INTEGER     NOT NULL,
			ip          TEXT,
			user_agent  TEXT,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_logs_user_created ON activity_logs (user_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_logs_request_id   ON activity_logs (request_id)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_logs_created_at   ON activity_logs (created_at DESC)`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Migration 202604151100 completed *******************************")
	return nil
}

func downCreateActivityLogs(ctx context.Context, tx *sql.Tx) error {
	logger.Log.Info("************************** Rolling back migration 202604151100 *******************************")

	for _, stmt := range []string{
		`DROP INDEX IF EXISTS idx_activity_logs_created_at`,
		`DROP INDEX IF EXISTS idx_activity_logs_request_id`,
		`DROP INDEX IF EXISTS idx_activity_logs_user_created`,
		`DROP TABLE IF EXISTS activity_logs`,
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}

	logger.Log.Info("************************** Rollback 202604151100 completed *******************************")
	return nil
}
