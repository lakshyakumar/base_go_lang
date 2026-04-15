package api

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

// registerCurrencyRoutes mounts the currency catalogue behind AuthMiddleware only.
// Currencies are reference metadata the frontend needs to render dropdowns — every
// authenticated user can read them, no permission gate. If write endpoints are
// added later, they should be gated by "currencies:edit" (see permission seed).
func registerCurrencyRoutes(
	r chi.Router,
	currencyHandler *handlers.CurrencyHandler,
	authMW func(http.Handler) http.Handler,
) {
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Get("/currencies", currencyHandler.ListCurrencies)
		r.Get("/currencies/{id}", currencyHandler.GetCurrency)
	})
}
