package service

import (
	"context"
	"math/big"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/google/uuid"
)

// CurrencyService owns reads of the currencies catalogue plus a thin wrapper
// over the Money math helpers. Math helpers are package-level functions for
// testability; the service surface makes them discoverable from a single
// injection point.
//
// No writes are exposed yet — the currencies table is managed via seeds. A
// future admin API can add Create/Update/Delete without changing read-side callers.
type CurrencyService interface {
	// GetCurrency returns a currency by UUID. Returns repository.ErrCurrencyNotFound when absent.
	GetCurrency(ctx context.Context, id string) (*params.CurrencyResponse, error)

	// GetCurrencyByCodeAndNetwork is the lookup-by-business-key path used inside
	// other services (e.g. webhook processors that receive a code + network from
	// PayRam and need the currency's decimals to interpret the amount).
	// Pass nil network for fiat.
	GetCurrencyByCodeAndNetwork(ctx context.Context, code string, network *string) (*params.CurrencyResponse, error)

	// ListCurrencies returns the paginated catalogue. Available to any authenticated
	// user — the list is reference metadata, not sensitive.
	ListCurrencies(ctx context.Context, p params.PaginationConditions) (*params.ListCurrenciesResponse, error)

	// ── Money math ──────────────────────────────────────────────────────────
	// Thin pass-throughs to the package-level helpers in money.go. Callers must
	// use these (or the helpers directly) rather than manipulating big.Ints by
	// hand — they enforce currency matching and nil-safety.

	// Add returns a + b. ErrCurrencyMismatch if the currencies differ.
	Add(a, b Money) (Money, error)
	// Subtract returns a - b. Result may be negative.
	Subtract(a, b Money) (Money, error)
	// Delta returns the signed difference a - b (synonym for Subtract, distinct name for call-site clarity).
	Delta(a, b Money) (Money, error)
	// Multiply returns m * factor. factor is a dimensionless integer.
	Multiply(m Money, factor *big.Int) (Money, error)
	// Divide returns m / divisor using Euclidean integer division. Remainder is dropped.
	Divide(m Money, divisor *big.Int) (Money, error)

	// ── Boundary helpers ────────────────────────────────────────────────────

	// ParseAmount converts a human-readable string (e.g. "100.50") into a Money
	// value scaled to the currency's smallest unit. Looks up decimals from the
	// currencies table — never hardcode a multiplier per CLAUDE.md.
	ParseAmount(ctx context.Context, currencyID uuid.UUID, human string) (Money, error)

	// FormatAmount is the inverse of ParseAmount: formats Money back to the
	// human-readable decimal string using the currency's decimals.
	FormatAmount(ctx context.Context, m Money) (string, error)
}
