package seeds

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type currencySeed struct {
	Code     string
	Name     string
	Decimals int
}

var defaultCurrencies = []currencySeed{
	{"USDC", "USD Coin", 6},
	{"USDT", "Tether USD", 6},
	{"BTC", "Bitcoin", 8},
	{"ETH", "Ethereum", 18},
	{"SOL", "Solana", 9},
}

func seedCurrencies(ctx context.Context, pool *pgxpool.Pool) error {
	for _, c := range defaultCurrencies {
		_, err := pool.Exec(ctx, `
			INSERT INTO currencies (code, name, decimals)
			VALUES ($1, $2, $3)
			ON CONFLICT (code) DO NOTHING
		`, c.Code, c.Name, c.Decimals)
		if err != nil {
			logger.Log.Errorf("seedCurrencies: failed to insert %s: %v", c.Code, err)
			return fmt.Errorf("seedCurrencies: %s: %w", c.Code, err)
		}
	}
	return nil
}
