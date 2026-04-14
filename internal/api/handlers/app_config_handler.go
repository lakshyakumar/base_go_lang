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

// AppConfigHandler handles HTTP requests for the app config domain.
type AppConfigHandler struct {
	appConfigService service.AppConfigService
}

// NewAppConfigHandler returns an AppConfigHandler wired to the given service.
func NewAppConfigHandler(appConfigService service.AppConfigService) *AppConfigHandler {
	return &AppConfigHandler{appConfigService: appConfigService}
}

// GetAllConfigs godoc
//
//	@Summary		List all config entries
//	@Description	Returns every key/value config entry stored in the database.
//	@Tags			config
//	@Produce		json
//	@Success		200	{object}	params.ListAppConfigsResponse
//	@Failure		500	{object}	map[string]string
//	@Router			/configs [get]
func (h *AppConfigHandler) GetAllConfigs(w http.ResponseWriter, r *http.Request) {
	resp, err := h.appConfigService.GetAllAppConfigs(r.Context())
	if err != nil {
		logger.Log.Errorf("AppConfigHandler -> GetAllConfigs: service error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to get configs"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetConfigByKey godoc
//
//	@Summary		Get config by key
//	@Description	Returns the value for a single config key. Returns 404 when the key does not exist.
//	@Tags			config
//	@Produce		json
//	@Param			key	path		string	true	"Config key (e.g. WEBHOOK_PROCESSOR_INTERVAL_SECS)"
//	@Success		200	{object}	params.AppConfigResponse
//	@Failure		404	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/configs/{key} [get]
func (h *AppConfigHandler) GetConfigByKey(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")

	value, err := h.appConfigService.GetAppConfigByKey(r.Context(), key)
	if err != nil {
		if errors.Is(err, repository.ErrAppConfigNotFound) {
			writeJSON(w, http.StatusNotFound, errorBody("NOT_FOUND", "config key not found"))
			return
		}
		logger.Log.Errorf("AppConfigHandler -> GetConfigByKey: service error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to get config"))
		return
	}

	writeJSON(w, http.StatusOK, &params.AppConfigResponse{Key: key, Value: value})
}
