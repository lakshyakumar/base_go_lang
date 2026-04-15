package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeHealthService is a test double that satisfies service.HealthService.
type fakeHealthService struct {
	livenessResp *params.LivenessResponse
	livenessErr  error
	checkResp    *params.HealthResponse
	checkErr     error
}

func (f *fakeHealthService) Liveness(_ context.Context) (*params.LivenessResponse, error) {
	return f.livenessResp, f.livenessErr
}

func (f *fakeHealthService) Check(_ context.Context) (*params.HealthResponse, error) {
	return f.checkResp, f.checkErr
}

type healthEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ── GET /health ───────────────────────────────────────────────────────────────

func TestHealthHandler_GetHealth_OK(t *testing.T) {
	svc := &fakeHealthService{
		livenessResp: &params.LivenessResponse{
			Status:    params.HEALTH_STATUS_OK,
			Version:   "0.1.0",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}

	h := handlers.NewHealthHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.GetHealth(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var e healthEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestHealthHandler_GetHealth_ServiceError(t *testing.T) {
	svc := &fakeHealthService{livenessErr: assert.AnError}

	h := handlers.NewHealthHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	h.GetHealth(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var e healthEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.False(t, e.Success)
	require.NotNil(t, e.Error)
	assert.Equal(t, "INTERNAL_ERROR", e.Error.Code)
}

// ── GET /health/live ──────────────────────────────────────────────────────────

func TestHealthHandler_GetLive_OK(t *testing.T) {
	svc := &fakeHealthService{
		checkResp: &params.HealthResponse{
			Status:    params.HEALTH_STATUS_OK,
			Version:   "0.1.0",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Checks:    params.HealthChecks{Database: "ok"},
		},
	}

	h := handlers.NewHealthHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()

	h.GetLive(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var e healthEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestHealthHandler_GetLive_Degraded(t *testing.T) {
	svc := &fakeHealthService{
		checkResp: &params.HealthResponse{
			Status:    params.HEALTH_STATUS_DEGRADED,
			Version:   "0.1.0",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Checks:    params.HealthChecks{Database: "unavailable"},
		},
	}

	h := handlers.NewHealthHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()

	h.GetLive(rec, req)

	require.Equal(t, http.StatusServiceUnavailable, rec.Code)

	var e healthEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestHealthHandler_GetLive_ServiceError(t *testing.T) {
	svc := &fakeHealthService{checkErr: assert.AnError}

	h := handlers.NewHealthHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()

	h.GetLive(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var e healthEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.False(t, e.Success)
	require.NotNil(t, e.Error)
	assert.Equal(t, "INTERNAL_ERROR", e.Error.Code)
}
