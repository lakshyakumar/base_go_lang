package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAppConfigService is a test double that satisfies service.AppConfigService.
type fakeAppConfigService struct {
	getAllResp *params.ListAppConfigsResponse
	getAllErr  error
	getByKey   string
	getByErr   error
}

func (f *fakeAppConfigService) GetAllAppConfigs(_ context.Context) (*params.ListAppConfigsResponse, error) {
	return f.getAllResp, f.getAllErr
}

func (f *fakeAppConfigService) GetAppConfigByKey(_ context.Context, _ string) (string, error) {
	return f.getByKey, f.getByErr
}

func (f *fakeAppConfigService) SetAppConfig(_ context.Context, _, _ string) error { return nil }

func (f *fakeAppConfigService) SyncFromEnv(_ context.Context) error { return nil }

// withChiKey injects a chi URL parameter so handlers can call chi.URLParam.
func withChiKey(r *http.Request, key, value string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(key, value)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

type configEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ── GET /configs ──────────────────────────────────────────────────────────────

func TestAppConfigHandler_GetAllConfigs_OK(t *testing.T) {
	svc := &fakeAppConfigService{
		getAllResp: &params.ListAppConfigsResponse{
			Configs: []params.AppConfigItem{
				{Key: "WEBHOOK_PROCESSOR_INTERVAL_SECS", Value: "10", Description: "poll interval"},
			},
		},
	}

	h := handlers.NewAppConfigHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/configs", nil)
	rec := httptest.NewRecorder()

	h.GetAllConfigs(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var e configEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestAppConfigHandler_GetAllConfigs_ServiceError(t *testing.T) {
	svc := &fakeAppConfigService{getAllErr: assert.AnError}

	h := handlers.NewAppConfigHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/configs", nil)
	rec := httptest.NewRecorder()

	h.GetAllConfigs(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	var e configEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.False(t, e.Success)
	require.NotNil(t, e.Error)
	assert.Equal(t, "INTERNAL_ERROR", e.Error.Code)
}

// ── GET /configs/{key} ────────────────────────────────────────────────────────

func TestAppConfigHandler_GetConfigByKey_OK(t *testing.T) {
	svc := &fakeAppConfigService{getByKey: "10"}

	h := handlers.NewAppConfigHandler(svc)
	req := withChiKey(httptest.NewRequest(http.MethodGet, "/configs/WEBHOOK_PROCESSOR_INTERVAL_SECS", nil), "key", "WEBHOOK_PROCESSOR_INTERVAL_SECS")
	rec := httptest.NewRecorder()

	h.GetConfigByKey(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var e configEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestAppConfigHandler_GetConfigByKey_NotFound(t *testing.T) {
	svc := &fakeAppConfigService{getByErr: repository.ErrAppConfigNotFound}

	h := handlers.NewAppConfigHandler(svc)
	req := withChiKey(httptest.NewRequest(http.MethodGet, "/configs/MISSING", nil), "key", "MISSING")
	rec := httptest.NewRecorder()

	h.GetConfigByKey(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)

	var e configEnvelope
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&e))
	assert.False(t, e.Success)
	require.NotNil(t, e.Error)
	assert.Equal(t, "NOT_FOUND", e.Error.Code)
}

func TestAppConfigHandler_GetConfigByKey_ServiceError(t *testing.T) {
	svc := &fakeAppConfigService{getByErr: assert.AnError}

	h := handlers.NewAppConfigHandler(svc)
	req := withChiKey(httptest.NewRequest(http.MethodGet, "/configs/SOME_KEY", nil), "key", "SOME_KEY")
	rec := httptest.NewRecorder()

	h.GetConfigByKey(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}
