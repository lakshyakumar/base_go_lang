package handlers

import (
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5"
)

// CurrencyHandler exposes the read-only currency catalogue.
type CurrencyHandler struct {
	currencyService service.CurrencyService
}

// NewCurrencyHandler returns a CurrencyHandler.
func NewCurrencyHandler(currencyService service.CurrencyService) *CurrencyHandler {
	return &CurrencyHandler{currencyService: currencyService}
}

// ListCurrencies godoc
//
//	@Summary		List currencies
//	@Description	Returns the paginated currency catalogue. Supports column filters (f.<col>=needle) and date ranges (dateFrom.<col>, dateTo.<col>). Default sort is updated_at DESC.
//	@Tags			currencies
//	@Produce		json
//	@Param			limit			query		int		false	"Page size (default 20, max 100)"
//	@Param			offset			query		int		false	"Row offset (default 0)"
//	@Param			sortBy			query		string	false	"Sort column (one of: updated_at, created_at, code, name, type)"
//	@Param			order			query		string	false	"asc | desc (default desc)"
//	@Param			f.code			query		string	false	"Contains filter on code"
//	@Param			f.name			query		string	false	"Contains filter on name"
//	@Param			f.type			query		string	false	"Contains filter on type"
//	@Param			f.network		query		string	false	"Contains filter on network"
//	@Param			dateFrom.created_at	query	string	false	"RFC3339 — created_at >= value"
//	@Param			dateTo.created_at	query	string	false	"RFC3339 — created_at <= value"
//	@Success		200	{object}	params.ListCurrenciesResponse
//	@Security	BearerAuth
//	@Router			/currencies [get]
func (h *CurrencyHandler) ListCurrencies(w http.ResponseWriter, r *http.Request) {
	p := params.ParseFromQuery(r)
	resp, err := h.currencyService.ListCurrencies(r.Context(), p)
	if err != nil {
		logger.Log.Errorf("CurrencyHandler -> ListCurrencies: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list currencies")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// GetCurrency godoc
//
//	@Summary		Get a currency by ID
//	@Tags			currencies
//	@Produce		json
//	@Param			id	path		string	true	"Currency UUID"
//	@Success		200	{object}	params.CurrencyResponse
//	@Security	BearerAuth
//	@Router			/currencies/{id} [get]
func (h *CurrencyHandler) GetCurrency(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.currencyService.GetCurrency(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrCurrencyNotFound) {
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "currency not found")
			return
		}
		logger.Log.Errorf("CurrencyHandler -> GetCurrency: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch currency")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}
