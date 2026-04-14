package api

import (
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

func registerHealthRoutes(r chi.Router, healthHandler *handlers.HealthHandler) {
	r.Get("/health", healthHandler.GetHealth)
	r.Get("/health/live", healthHandler.GetLive)
}
