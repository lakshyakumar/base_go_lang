package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
)

// HealthHandler handles HTTP requests for the health domain.
type HealthHandler struct {
	healthService service.HealthService
}

// NewHealthHandler returns a HealthHandler wired to the given service.
func NewHealthHandler(healthService service.HealthService) *HealthHandler {
	return &HealthHandler{healthService: healthService}
}

// GetHealth godoc
//
//	@Summary		Liveness check
//	@Description	Returns OK while the process is alive. Does not probe any dependency.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	params.LivenessResponse
//	@Failure		500	{object}	map[string]string
//	@Router			/health [get]
func (h *HealthHandler) GetHealth(w http.ResponseWriter, r *http.Request) {
	resp, err := h.healthService.Liveness(r.Context())
	if err != nil {
		logger.Log.Errorf("HealthHandler -> GetHealth: service error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "liveness check failed"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetLive godoc
//
//	@Summary		Readiness check
//	@Description	Probes all dependencies (DB). Returns 503 when any probe fails.
//	@Tags			health
//	@Produce		json
//	@Success		200	{object}	params.HealthResponse
//	@Failure		503	{object}	params.HealthResponse
//	@Failure		500	{object}	map[string]string
//	@Router			/health/live [get]
func (h *HealthHandler) GetLive(w http.ResponseWriter, r *http.Request) {
	resp, err := h.healthService.Check(r.Context())
	if err != nil {
		logger.Log.Errorf("HealthHandler -> GetLive: service error: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "readiness check failed"))
		return
	}

	statusCode := http.StatusOK
	if resp.Status == params.HEALTH_STATUS_DEGRADED {
		statusCode = http.StatusServiceUnavailable
	}

	writeJSON(w, statusCode, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Log.Errorf("writeJSON: failed to encode response: %v", err)
	}
}

func errorBody(code, message string) map[string]string {
	return map[string]string{"code": code, "message": message}
}
