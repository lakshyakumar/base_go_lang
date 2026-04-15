package repository

import (
	"context"
	"errors"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/google/uuid"
)

// Sentinel errors for the currency domain.
var (
	ErrCurrencyNotFound = errors.New("currency not found")
)

// CurrencyRepo defines data-access operations for the currencies table.
type CurrencyRepo interface {
	// GetCurrencyByID returns the currency with the given UUID.
	// Returns ErrCurrencyNotFound when absent.
	GetCurrencyByID(ctx context.Context, id uuid.UUID) (*models.Currency, error)

	// GetCurrencyByCodeAndNetwork returns the currency with the given code and network.
	// Network may be nil for fiat. Returns ErrCurrencyNotFound when absent.
	GetCurrencyByCodeAndNetwork(ctx context.Context, code string, network *string) (*models.Currency, error)

	// GetCurrencies returns a paginated list of currencies plus the total count.
	GetCurrencies(ctx context.Context, p params.PaginationConditions) ([]models.Currency, int64, error)
}
