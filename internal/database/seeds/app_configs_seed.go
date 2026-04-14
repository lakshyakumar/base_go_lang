package seeds

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type appConfigSeed struct {
	Key         string
	Value       string
	Description string
}

var defaultAppConfigs = []appConfigSeed{
	{
		Key:         "WEBHOOK_PROCESSOR_INTERVAL_SECS",
		Value:       "10",
		Description: "Poll interval in seconds for the webhook processor job",
	},
}

func seedAppConfigs(ctx context.Context, pool *pgxpool.Pool) error {
	for _, c := range defaultAppConfigs {
		_, err := pool.Exec(ctx, `
			INSERT INTO app_configs (key, value, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (key) DO NOTHING
		`, c.Key, c.Value, c.Description)
		if err != nil {
			logger.Log.Errorf("seedAppConfigs: failed to insert %s: %v", c.Key, err)
			return fmt.Errorf("seedAppConfigs: %s: %w", c.Key, err)
		}
	}
	return nil
}
