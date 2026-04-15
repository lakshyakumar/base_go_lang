package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type currencyRepoImpl struct {
	db *pgxpool.Pool
}

// NewCurrencyRepo returns a CurrencyRepo backed by the given pool.
func NewCurrencyRepo(db *pgxpool.Pool) CurrencyRepo {
	return &currencyRepoImpl{db: db}
}

func (r *currencyRepoImpl) GetCurrencyByID(ctx context.Context, id uuid.UUID) (*models.Currency, error) {
	var c models.Currency
	err := r.db.QueryRow(ctx, `
		SELECT id, code, name, type, network, decimals, logo_url, created_at, updated_at
		FROM currencies WHERE id = $1
	`, id).Scan(
		&c.ID, &c.Code, &c.Name, &c.Type, &c.Network, &c.Decimals, &c.LogoURL,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCurrencyNotFound
		}
		logger.Log.Errorf("currencyRepoImpl -> GetCurrencyByID: %v", err)
		return nil, fmt.Errorf("currencyRepoImpl -> GetCurrencyByID: %w", err)
	}
	return &c, nil
}

func (r *currencyRepoImpl) GetCurrencyByCodeAndNetwork(ctx context.Context, code string, network *string) (*models.Currency, error) {
	var c models.Currency
	// COALESCE matches the unique index (code, COALESCE(network, '')) so fiat
	// lookups (nil network) collapse to the empty-string bucket consistently.
	err := r.db.QueryRow(ctx, `
		SELECT id, code, name, type, network, decimals, logo_url, created_at, updated_at
		FROM currencies
		WHERE code = $1 AND COALESCE(network, '') = COALESCE($2, '')
	`, code, network).Scan(
		&c.ID, &c.Code, &c.Name, &c.Type, &c.Network, &c.Decimals, &c.LogoURL,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCurrencyNotFound
		}
		logger.Log.Errorf("currencyRepoImpl -> GetCurrencyByCodeAndNetwork: %v", err)
		return nil, fmt.Errorf("currencyRepoImpl -> GetCurrencyByCodeAndNetwork: %w", err)
	}
	return &c, nil
}

// currencyAllowedColumns declares which currency columns participate in filter / sort grammar.
var currencyAllowedColumns = params.AllowedColumns{
	Sortable:   []string{"updated_at", "created_at", "code", "name", "type"},
	Searchable: []string{"code", "name", "type", "network"},
	DateRange:  []string{"created_at", "updated_at"},
}

func (r *currencyRepoImpl) GetCurrencies(ctx context.Context, p params.PaginationConditions) ([]models.Currency, int64, error) {
	ap := p.Apply(currencyAllowedColumns)
	where := ap.WhereSQL("1=1")

	var total int64
	if err := r.db.QueryRow(ctx,
		fmt.Sprintf("SELECT COUNT(*) FROM currencies WHERE %s", where),
		ap.FilterArgs...,
	).Scan(&total); err != nil {
		logger.Log.Errorf("currencyRepoImpl -> GetCurrencies: count failed: %v", err)
		return nil, 0, fmt.Errorf("currencyRepoImpl -> GetCurrencies: %w", err)
	}

	tail, tailArgs := ap.TailSQL(0)
	dataArgs := append(append([]any{}, ap.FilterArgs...), tailArgs...)

	rows, err := r.db.Query(ctx, fmt.Sprintf(`
		SELECT id, code, name, type, network, decimals, logo_url, created_at, updated_at
		FROM currencies WHERE %s %s
	`, where, tail), dataArgs...)
	if err != nil {
		logger.Log.Errorf("currencyRepoImpl -> GetCurrencies: %v", err)
		return nil, 0, fmt.Errorf("currencyRepoImpl -> GetCurrencies: %w", err)
	}
	defer rows.Close()

	var out []models.Currency
	for rows.Next() {
		var c models.Currency
		if err := rows.Scan(
			&c.ID, &c.Code, &c.Name, &c.Type, &c.Network, &c.Decimals, &c.LogoURL,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			logger.Log.Errorf("currencyRepoImpl -> GetCurrencies: scan: %v", err)
			return nil, 0, fmt.Errorf("currencyRepoImpl -> GetCurrencies: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("currencyRepoImpl -> GetCurrencies: %w", err)
	}
	return out, total, nil
}
