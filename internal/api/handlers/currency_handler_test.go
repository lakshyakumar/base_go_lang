package handlers_test

import (
	"context"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// ── fake currency service ────────────────────────────────────────────────────

type fakeCurrencyService struct {
	getResp  *params.CurrencyResponse
	getErr   error
	listResp *params.ListCurrenciesResponse
	listErr  error
}

func (f *fakeCurrencyService) GetCurrency(_ context.Context, _ string) (*params.CurrencyResponse, error) {
	return f.getResp, f.getErr
}
func (f *fakeCurrencyService) GetCurrencyByCodeAndNetwork(_ context.Context, _ string, _ *string) (*params.CurrencyResponse, error) {
	return f.getResp, f.getErr
}
func (f *fakeCurrencyService) ListCurrencies(_ context.Context, _ params.PaginationConditions) (*params.ListCurrenciesResponse, error) {
	return f.listResp, f.listErr
}
func (f *fakeCurrencyService) Add(a, _ service.Money) (service.Money, error)      { return a, nil }
func (f *fakeCurrencyService) Subtract(a, _ service.Money) (service.Money, error) { return a, nil }
func (f *fakeCurrencyService) Delta(a, _ service.Money) (service.Money, error)    { return a, nil }
func (f *fakeCurrencyService) Multiply(m service.Money, _ *big.Int) (service.Money, error) {
	return m, nil
}
func (f *fakeCurrencyService) Divide(m service.Money, _ *big.Int) (service.Money, error) {
	return m, nil
}
func (f *fakeCurrencyService) ParseAmount(_ context.Context, id uuid.UUID, _ string) (service.Money, error) {
	return service.Money{CurrencyID: id, Amount: big.NewInt(0)}, nil
}
func (f *fakeCurrencyService) FormatAmount(_ context.Context, _ service.Money) (string, error) {
	return "0", nil
}

// ── tests ────────────────────────────────────────────────────────────────────

func TestCurrencyHandler_ListCurrencies_200(t *testing.T) {
	svc := &fakeCurrencyService{listResp: &params.ListCurrenciesResponse{Total: 0}}
	h := handlers.NewCurrencyHandler(svc)

	r := httptest.NewRequest(http.MethodGet, "/currencies", nil)
	w := httptest.NewRecorder()
	h.ListCurrencies(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestCurrencyHandler_ListCurrencies_500(t *testing.T) {
	svc := &fakeCurrencyService{listErr: errors.New("db down")}
	h := handlers.NewCurrencyHandler(svc)

	r := httptest.NewRequest(http.MethodGet, "/currencies", nil)
	w := httptest.NewRecorder()
	h.ListCurrencies(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCurrencyHandler_GetCurrency_200(t *testing.T) {
	svc := &fakeCurrencyService{getResp: &params.CurrencyResponse{Code: "USDT"}}
	h := handlers.NewCurrencyHandler(svc)

	r := withChiPath(httptest.NewRequest(http.MethodGet, "/currencies/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.GetCurrency(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestCurrencyHandler_GetCurrency_404(t *testing.T) {
	svc := &fakeCurrencyService{getErr: repository.ErrCurrencyNotFound}
	h := handlers.NewCurrencyHandler(svc)

	r := withChiPath(httptest.NewRequest(http.MethodGet, "/currencies/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.GetCurrency(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestCurrencyHandler_GetCurrency_500(t *testing.T) {
	svc := &fakeCurrencyService{getErr: errors.New("db down")}
	h := handlers.NewCurrencyHandler(svc)

	r := withChiPath(httptest.NewRequest(http.MethodGet, "/currencies/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.GetCurrency(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

// unused-guards: keep chi import referenced even if withChiPath moves later.
var _ = chi.NewRouteContext
