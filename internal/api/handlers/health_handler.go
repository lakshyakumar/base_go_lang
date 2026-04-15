package handlers

import (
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
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "liveness check failed")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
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
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "readiness check failed")
		return
	}

	statusCode := http.StatusOK
	if resp.Status == params.HEALTH_STATUS_DEGRADED {
		statusCode = http.StatusServiceUnavailable
	}

	writeSuccess(w, r, statusCode, resp)
}
