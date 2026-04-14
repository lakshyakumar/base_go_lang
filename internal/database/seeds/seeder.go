package seeds

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Run executes every seeder in dependency order.
// All seeders must be idempotent — safe to call multiple times.
func Run(pool *pgxpool.Pool) error {
	seeders := []struct {
		name string
		fn   func(context.Context, *pgxpool.Pool) error
	}{
		{"currencies", seedCurrencies},
		{"app_configs", seedAppConfigs},
	}

	ctx := context.Background()
	for _, s := range seeders {
		logger.Log.Infof("seeds.Run: running seeder %q", s.name)
		if err := s.fn(ctx, pool); err != nil {
			logger.Log.Errorf("seeds.Run: seeder %q failed: %v", s.name, err)
			return fmt.Errorf("seeder %q: %w", s.name, err)
		}
		logger.Log.Infof("seeds.Run: seeder %q completed", s.name)
	}
	return nil
}
