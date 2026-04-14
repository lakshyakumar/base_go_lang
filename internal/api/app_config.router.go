package api

import (
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

func registerAppConfigRoutes(r chi.Router, h *handlers.AppConfigHandler) {
	r.Get("/configs", h.GetAllConfigs)
	r.Get("/configs/{key}", h.GetConfigByKey)
}
