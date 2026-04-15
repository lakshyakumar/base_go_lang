package service_test

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── fake currency repo ───────────────────────────────────────────────────────

type fakeCurrencyRepo struct {
	byID       map[uuid.UUID]*models.Currency
	getByIDErr error
	listErr    error
}

func newFakeCurrencyRepo() *fakeCurrencyRepo {
	return &fakeCurrencyRepo{byID: map[uuid.UUID]*models.Currency{}}
}

func (f *fakeCurrencyRepo) add(c *models.Currency) { f.byID[c.ID] = c }

func (f *fakeCurrencyRepo) GetCurrencyByID(_ context.Context, id uuid.UUID) (*models.Currency, error) {
	if f.getByIDErr != nil {
		return nil, f.getByIDErr
	}
	c, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrCurrencyNotFound
	}
	return c, nil
}

func (f *fakeCurrencyRepo) GetCurrencyByCodeAndNetwork(_ context.Context, code string, network *string) (*models.Currency, error) {
	for _, c := range f.byID {
		if c.Code != code {
			continue
		}
		if network == nil && c.Network == nil {
			return c, nil
		}
		if network != nil && c.Network != nil && *network == *c.Network {
			return c, nil
		}
	}
	return nil, repository.ErrCurrencyNotFound
}

func (f *fakeCurrencyRepo) GetCurrencies(_ context.Context, _ params.PaginationConditions) ([]models.Currency, int64, error) {
	if f.listErr != nil {
		return nil, 0, f.listErr
	}
	out := make([]models.Currency, 0, len(f.byID))
	for _, c := range f.byID {
		out = append(out, *c)
	}
	return out, int64(len(out)), nil
}

// ── helpers ──────────────────────────────────────────────────────────────────

func newUSDT() *models.Currency {
	net := "ethereum"
	return &models.Currency{
		BaseModel: models.NewBaseModel(),
		Code:      "USDT",
		Name:      "Tether USD",
		Type:      "token",
		Network:   &net,
		Decimals:  6,
	}
}

// ── GetCurrency ──────────────────────────────────────────────────────────────

func TestCurrencyService_GetCurrency_OK(t *testing.T) {
	repo := newFakeCurrencyRepo()
	usdt := newUSDT()
	repo.add(usdt)
	svc := service.NewCurrencyService(repo)

	got, err := svc.GetCurrency(context.Background(), usdt.ID.String())
	require.NoError(t, err)
	assert.Equal(t, "USDT", got.Code)
	assert.Equal(t, 6, got.Decimals)
	assert.Equal(t, usdt.ID.String(), got.ID)
}

func TestCurrencyService_GetCurrency_NotFound(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())

	_, err := svc.GetCurrency(context.Background(), uuid.New().String())
	require.ErrorIs(t, err, repository.ErrCurrencyNotFound)
}

func TestCurrencyService_GetCurrency_InvalidUUID(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())

	_, err := svc.GetCurrency(context.Background(), "not-a-uuid")
	require.Error(t, err) // wraps uuid.Parse error
}

// ── GetCurrencyByCodeAndNetwork ──────────────────────────────────────────────

func TestCurrencyService_GetCurrencyByCodeAndNetwork_OK(t *testing.T) {
	repo := newFakeCurrencyRepo()
	usdt := newUSDT()
	repo.add(usdt)
	svc := service.NewCurrencyService(repo)

	got, err := svc.GetCurrencyByCodeAndNetwork(context.Background(), "USDT", usdt.Network)
	require.NoError(t, err)
	assert.Equal(t, usdt.ID.String(), got.ID)
}

func TestCurrencyService_GetCurrencyByCodeAndNetwork_NotFound(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())

	_, err := svc.GetCurrencyByCodeAndNetwork(context.Background(), "XYZ", nil)
	require.ErrorIs(t, err, repository.ErrCurrencyNotFound)
}

// ── ListCurrencies ───────────────────────────────────────────────────────────

func TestCurrencyService_ListCurrencies_OK(t *testing.T) {
	repo := newFakeCurrencyRepo()
	repo.add(newUSDT())
	svc := service.NewCurrencyService(repo)

	limit := 20
	offset := 0
	resp, err := svc.ListCurrencies(context.Background(), params.PaginationConditions{
		Limit:  &limit,
		Offset: &offset,
	})
	require.NoError(t, err)
	assert.Equal(t, int64(1), resp.Total)
	assert.Equal(t, 20, resp.Limit)
	assert.Equal(t, 0, resp.Offset)
	require.Len(t, resp.Currencies, 1)
	assert.Equal(t, "USDT", resp.Currencies[0].Code)
}

func TestCurrencyService_ListCurrencies_RepoError(t *testing.T) {
	repo := newFakeCurrencyRepo()
	repo.listErr = errors.New("db down")
	svc := service.NewCurrencyService(repo)

	_, err := svc.ListCurrencies(context.Background(), params.PaginationConditions{})
	require.Error(t, err)
}

// ── Math pass-throughs ───────────────────────────────────────────────────────

func TestCurrencyService_Add_DelegatesToHelper(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())
	id := uuid.New()

	got, err := svc.Add(
		service.Money{CurrencyID: id, Amount: big.NewInt(100)},
		service.Money{CurrencyID: id, Amount: big.NewInt(50)},
	)
	require.NoError(t, err)
	assert.Equal(t, int64(150), got.Amount.Int64())
}

func TestCurrencyService_Subtract_DelegatesToHelper(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())
	id := uuid.New()

	got, err := svc.Subtract(
		service.Money{CurrencyID: id, Amount: big.NewInt(100)},
		service.Money{CurrencyID: id, Amount: big.NewInt(25)},
	)
	require.NoError(t, err)
	assert.Equal(t, int64(75), got.Amount.Int64())
}

func TestCurrencyService_Delta_MatchesSubtract(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())
	id := uuid.New()
	a := service.Money{CurrencyID: id, Amount: big.NewInt(10)}
	b := service.Money{CurrencyID: id, Amount: big.NewInt(3)}

	sub, _ := svc.Subtract(a, b)
	del, _ := svc.Delta(a, b)
	assert.Equal(t, sub.Amount.String(), del.Amount.String())
}

func TestCurrencyService_Multiply(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())
	id := uuid.New()

	got, err := svc.Multiply(service.Money{CurrencyID: id, Amount: big.NewInt(10)}, big.NewInt(7))
	require.NoError(t, err)
	assert.Equal(t, int64(70), got.Amount.Int64())
}

func TestCurrencyService_Divide(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())
	id := uuid.New()

	got, err := svc.Divide(service.Money{CurrencyID: id, Amount: big.NewInt(10)}, big.NewInt(3))
	require.NoError(t, err)
	assert.Equal(t, int64(3), got.Amount.Int64())
}

func TestCurrencyService_Divide_ByZero(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())
	id := uuid.New()

	_, err := svc.Divide(service.Money{CurrencyID: id, Amount: big.NewInt(10)}, big.NewInt(0))
	require.ErrorIs(t, err, service.ErrDivideByZero)
}

func TestCurrencyService_Add_CurrencyMismatch(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())

	_, err := svc.Add(
		service.Money{CurrencyID: uuid.New(), Amount: big.NewInt(100)},
		service.Money{CurrencyID: uuid.New(), Amount: big.NewInt(50)},
	)
	require.ErrorIs(t, err, service.ErrCurrencyMismatch)
}

// ── Boundary helpers: ParseAmount / FormatAmount ─────────────────────────────

func TestCurrencyService_ParseAmount_LooksUpDecimals(t *testing.T) {
	repo := newFakeCurrencyRepo()
	usdt := newUSDT() // 6 decimals
	repo.add(usdt)
	svc := service.NewCurrencyService(repo)

	got, err := svc.ParseAmount(context.Background(), usdt.ID, "100.5")
	require.NoError(t, err)
	// 100.5 at 6 decimals → 100500000
	assert.Equal(t, "100500000", got.Amount.String())
	assert.Equal(t, usdt.ID, got.CurrencyID)
}

func TestCurrencyService_ParseAmount_CurrencyNotFound(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())

	_, err := svc.ParseAmount(context.Background(), uuid.New(), "100")
	require.ErrorIs(t, err, repository.ErrCurrencyNotFound)
}

func TestCurrencyService_FormatAmount_UsesCurrencyDecimals(t *testing.T) {
	repo := newFakeCurrencyRepo()
	usdt := newUSDT() // 6 decimals
	repo.add(usdt)
	svc := service.NewCurrencyService(repo)

	got, err := svc.FormatAmount(context.Background(), service.Money{
		CurrencyID: usdt.ID,
		Amount:     big.NewInt(100500000),
	})
	require.NoError(t, err)
	assert.Equal(t, "100.500000", got)
}

func TestCurrencyService_FormatAmount_CurrencyNotFound(t *testing.T) {
	svc := service.NewCurrencyService(newFakeCurrencyRepo())

	_, err := svc.FormatAmount(context.Background(), service.Money{
		CurrencyID: uuid.New(),
		Amount:     big.NewInt(1),
	})
	require.Error(t, err)
}

func TestCurrencyService_ParseFormat_RoundTrip(t *testing.T) {
	repo := newFakeCurrencyRepo()
	usdt := newUSDT()
	repo.add(usdt)
	svc := service.NewCurrencyService(repo)

	ctx := context.Background()
	parsed, err := svc.ParseAmount(ctx, usdt.ID, "1234.567890")
	require.NoError(t, err)
	formatted, err := svc.FormatAmount(ctx, parsed)
	require.NoError(t, err)
	assert.Equal(t, "1234.567890", formatted)
}
