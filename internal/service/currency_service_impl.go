package service

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/google/uuid"
)

type currencyServiceImpl struct {
	currencyRepo repository.CurrencyRepo
}

// NewCurrencyService constructs a CurrencyService.
func NewCurrencyService(currencyRepo repository.CurrencyRepo) CurrencyService {
	return &currencyServiceImpl{currencyRepo: currencyRepo}
}

// Init / Name satisfy InitializableService. CurrencyService has no cross-service deps today.
func (s *currencyServiceImpl) Init(_ *ServiceRegistry) {}
func (s *currencyServiceImpl) Name() string            { return CURRENCY_SERVICE }

// ── Reads ────────────────────────────────────────────────────────────────────

func (s *currencyServiceImpl) GetCurrency(ctx context.Context, id string) (*params.CurrencyResponse, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("currencyServiceImpl -> GetCurrency: invalid id: %w", err)
	}
	c, err := s.currencyRepo.GetCurrencyByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	resp := toCurrencyResponse(c)
	return &resp, nil
}

func (s *currencyServiceImpl) GetCurrencyByCodeAndNetwork(ctx context.Context, code string, network *string) (*params.CurrencyResponse, error) {
	c, err := s.currencyRepo.GetCurrencyByCodeAndNetwork(ctx, code, network)
	if err != nil {
		return nil, err
	}
	resp := toCurrencyResponse(c)
	return &resp, nil
}

func (s *currencyServiceImpl) ListCurrencies(ctx context.Context, p params.PaginationConditions) (*params.ListCurrenciesResponse, error) {
	list, total, err := s.currencyRepo.GetCurrencies(ctx, p)
	if err != nil {
		logger.Log.Errorf("currencyServiceImpl -> ListCurrencies: %v", err)
		return nil, fmt.Errorf("currencyServiceImpl -> ListCurrencies: %w", err)
	}
	out := make([]params.CurrencyResponse, 0, len(list))
	for i := range list {
		out = append(out, toCurrencyResponse(&list[i]))
	}
	return &params.ListCurrenciesResponse{
		Currencies: out,
		Total:      total,
		Limit:      p.ResolvedLimit(),
		Offset:     p.ResolvedOffset(),
	}, nil
}

// ── Math pass-throughs ───────────────────────────────────────────────────────

func (s *currencyServiceImpl) Add(a, b Money) (Money, error)      { return AddMoney(a, b) }
func (s *currencyServiceImpl) Subtract(a, b Money) (Money, error) { return SubtractMoney(a, b) }
func (s *currencyServiceImpl) Delta(a, b Money) (Money, error)    { return DeltaMoney(a, b) }
func (s *currencyServiceImpl) Multiply(m Money, f *big.Int) (Money, error) {
	return MultiplyMoney(m, f)
}
func (s *currencyServiceImpl) Divide(m Money, d *big.Int) (Money, error) { return DivideMoney(m, d) }

// ── Boundary helpers ─────────────────────────────────────────────────────────

func (s *currencyServiceImpl) ParseAmount(ctx context.Context, currencyID uuid.UUID, human string) (Money, error) {
	c, err := s.currencyRepo.GetCurrencyByID(ctx, currencyID)
	if err != nil {
		return Money{}, fmt.Errorf("currencyServiceImpl -> ParseAmount: %w", err)
	}
	return ParseMoney(currencyID, c.Decimals, human)
}

func (s *currencyServiceImpl) FormatAmount(ctx context.Context, m Money) (string, error) {
	c, err := s.currencyRepo.GetCurrencyByID(ctx, m.CurrencyID)
	if err != nil {
		return "", fmt.Errorf("currencyServiceImpl -> FormatAmount: %w", err)
	}
	return FormatMoney(m, c.Decimals)
}

// ── Mapping ──────────────────────────────────────────────────────────────────

func toCurrencyResponse(c *models.Currency) params.CurrencyResponse {
	return params.CurrencyResponse{
		ID:        c.ID.String(),
		Code:      c.Code,
		Name:      c.Name,
		Type:      c.Type,
		Network:   c.Network,
		Decimals:  c.Decimals,
		LogoURL:   c.LogoURL,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: c.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
