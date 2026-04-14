package seeds

import (
	"context"
	"fmt"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type currencySeed struct {
	Code      string
	Name      string
	Type      string
	Network   *string
	IsTestnet bool
	Decimals  int
	LogoURL   *string
}

func net(s string) *string  { return &s }
func logo(s string) *string { return &s }

var defaultCurrencies = []currencySeed{
	// ── Fiat ───────────────────────────────────────────────────────────────────
	{
		Code: "USD", Name: "US Dollar", Type: "fiat",
		Network: nil, IsTestnet: false, Decimals: 2,
		LogoURL: logo("https://flagcdn.com/us.svg"),
	},
	{
		Code: "EUR", Name: "Euro", Type: "fiat",
		Network: nil, IsTestnet: false, Decimals: 2,
		LogoURL: logo("https://flagcdn.com/eu.svg"),
	},
	{
		Code: "GBP", Name: "British Pound", Type: "fiat",
		Network: nil, IsTestnet: false, Decimals: 2,
		LogoURL: logo("https://flagcdn.com/gb.svg"),
	},

	// ── Tokens ─────────────────────────────────────────────────────────────────
	{
		Code: "USDT", Name: "Tether USD", Type: "token",
		Network: net("ethereum"), IsTestnet: false, Decimals: 6,
		LogoURL: logo("https://assets.coingecko.com/coins/images/325/large/Tether.png"),
	},
	{
		Code: "USDT", Name: "Tether USD", Type: "token",
		Network: net("tron"), IsTestnet: false, Decimals: 6,
		LogoURL: logo("https://assets.coingecko.com/coins/images/325/large/Tether.png"),
	},
}

func seedCurrencies(ctx context.Context, pool *pgxpool.Pool) error {
	for _, c := range defaultCurrencies {
		_, err := pool.Exec(ctx, `
			INSERT INTO currencies (code, name, type, network, is_testnet, decimals, logo_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (code, COALESCE(network, ''), is_testnet) DO NOTHING
		`, c.Code, c.Name, c.Type, c.Network, c.IsTestnet, c.Decimals, c.LogoURL)
		if err != nil {
			logger.Log.Errorf("seedCurrencies: failed to insert %s/%v: %v", c.Code, c.Network, err)
			return fmt.Errorf("seedCurrencies: %s: %w", c.Code, err)
		}
	}
	return nil
}
