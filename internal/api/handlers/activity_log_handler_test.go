package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── fake activity-log service ────────────────────────────────────────────────

type fakeActivityLogService struct {
	byUserCalls  int
	byUserResp   *params.ListActivityLogsResponse
	byUserErr    error
	byUserLastID uuid.UUID

	allCalls int
	allResp  *params.ListActivityLogsResponse
	allErr   error
}

func (f *fakeActivityLogService) Record(_ context.Context, _ service.RecordActivityInput) error {
	return nil
}

func (f *fakeActivityLogService) ListByUserID(_ context.Context, userID uuid.UUID, _ params.PaginationConditions) (*params.ListActivityLogsResponse, error) {
	f.byUserCalls++
	f.byUserLastID = userID
	return f.byUserResp, f.byUserErr
}

func (f *fakeActivityLogService) ListAll(_ context.Context, _ params.PaginationConditions) (*params.ListActivityLogsResponse, error) {
	f.allCalls++
	return f.allResp, f.allErr
}

// ── fake permission service ──────────────────────────────────────────────────

// Slim local fake — only HasPermission is exercised by the handler. The
// other ServiceRegistry methods are stubbed to satisfy the interface.
type fakeActivityPermissionService struct {
	hasPermResp bool
	hasPermErr  error
}

func (f *fakeActivityPermissionService) RegisterAll(_ context.Context, _ []repository.PermissionSeed) error {
	return nil
}
func (f *fakeActivityPermissionService) GetRoleSlugsForUser(_ context.Context, _ uuid.UUID) ([]string, error) {
	return nil, nil
}
func (f *fakeActivityPermissionService) ResolveUserPermissions(_ context.Context, _ uuid.UUID) (service.PermissionSet, error) {
	return nil, nil
}
func (f *fakeActivityPermissionService) HasPermission(_ context.Context, _ uuid.UUID, _, _ string) (bool, error) {
	return f.hasPermResp, f.hasPermErr
}
func (f *fakeActivityPermissionService) ListAll(_ context.Context, _ params.PaginationConditions) (*params.ListPermissionsResponse, error) {
	return nil, nil
}
func (f *fakeActivityPermissionService) Cache() service.PermissionCache { return nil }

// ── helpers ──────────────────────────────────────────────────────────────────

func newActivityHandler(svc *fakeActivityLogService, isAdmin bool) *handlers.ActivityLogHandler {
	return handlers.NewActivityLogHandler(svc, &fakeActivityPermissionService{hasPermResp: isAdmin})
}

func newActivityHandlerWithPermErr(svc *fakeActivityLogService, err error) *handlers.ActivityLogHandler {
	return handlers.NewActivityLogHandler(svc, &fakeActivityPermissionService{hasPermErr: err})
}

func withCallerID(r *http.Request, callerID string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), middlewares.UserIDKey, callerID))
}

func decodeListResp(t *testing.T, w *httptest.ResponseRecorder) params.ListActivityLogsResponse {
	t.Helper()
	var envelope struct {
		Success bool                            `json:"success"`
		Data    params.ListActivityLogsResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&envelope))
	require.True(t, envelope.Success)
	return envelope.Data
}

// ── auth gate ────────────────────────────────────────────────────────────────

func TestActivityLogHandler_ListActivities_401WithoutUserID(t *testing.T) {
	h := newActivityHandler(&fakeActivityLogService{}, false)

	r := httptest.NewRequest(http.MethodGet, "/activities", nil)
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestActivityLogHandler_ListActivities_401WithBadUserID(t *testing.T) {
	h := newActivityHandler(&fakeActivityLogService{}, false)

	r := withCallerID(httptest.NewRequest(http.MethodGet, "/activities", nil), "not-a-uuid")
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

// ── non-admin caller ─────────────────────────────────────────────────────────

func TestActivityLogHandler_ListActivities_NonAdmin_NoQuery_ScopesToSelf(t *testing.T) {
	caller := uuid.New()
	svc := &fakeActivityLogService{byUserResp: &params.ListActivityLogsResponse{Total: 2}}
	h := newActivityHandler(svc, false)

	r := withCallerID(httptest.NewRequest(http.MethodGet, "/activities", nil), caller.String())
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, svc.byUserCalls, "must call ListByUserID")
	assert.Equal(t, 0, svc.allCalls, "must NOT call ListAll for non-admin")
	assert.Equal(t, caller, svc.byUserLastID, "must scope to caller")
	assert.Equal(t, int64(2), decodeListResp(t, w).Total)
}

func TestActivityLogHandler_ListActivities_NonAdmin_OwnUserIDIsNoOp(t *testing.T) {
	caller := uuid.New()
	svc := &fakeActivityLogService{byUserResp: &params.ListActivityLogsResponse{Total: 1}}
	h := newActivityHandler(svc, false)

	r := withCallerID(
		httptest.NewRequest(http.MethodGet, "/activities?userId="+caller.String(), nil),
		caller.String(),
	)
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusOK, w.Code, "asking for one's own log is allowed even without permission")
	assert.Equal(t, caller, svc.byUserLastID)
}

func TestActivityLogHandler_ListActivities_NonAdmin_OtherUserID_403(t *testing.T) {
	caller := uuid.New()
	other := uuid.New()
	svc := &fakeActivityLogService{}
	h := newActivityHandler(svc, false)

	r := withCallerID(
		httptest.NewRequest(http.MethodGet, "/activities?userId="+other.String(), nil),
		caller.String(),
	)
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, 0, svc.byUserCalls, "must not query the DB once permission is denied")
	assert.Equal(t, 0, svc.allCalls)
}

// ── admin caller ─────────────────────────────────────────────────────────────

func TestActivityLogHandler_ListActivities_Admin_NoQuery_ListsAll(t *testing.T) {
	caller := uuid.New()
	svc := &fakeActivityLogService{allResp: &params.ListActivityLogsResponse{Total: 99}}
	h := newActivityHandler(svc, true)

	r := withCallerID(httptest.NewRequest(http.MethodGet, "/activities", nil), caller.String())
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, svc.allCalls, "must call ListAll for admin without ?userId")
	assert.Equal(t, 0, svc.byUserCalls)
	assert.Equal(t, int64(99), decodeListResp(t, w).Total)
}

func TestActivityLogHandler_ListActivities_Admin_WithUserID_ScopesToTarget(t *testing.T) {
	caller := uuid.New()
	target := uuid.New()
	svc := &fakeActivityLogService{byUserResp: &params.ListActivityLogsResponse{Total: 5}}
	h := newActivityHandler(svc, true)

	r := withCallerID(
		httptest.NewRequest(http.MethodGet, "/activities?userId="+target.String(), nil),
		caller.String(),
	)
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, svc.byUserCalls)
	assert.Equal(t, target, svc.byUserLastID, "admin scoped to ?userId target")
	assert.Equal(t, 0, svc.allCalls, "must not list all when ?userId is provided")
}

func TestActivityLogHandler_ListActivities_Admin_OwnUserID_ScopesToSelf(t *testing.T) {
	caller := uuid.New()
	svc := &fakeActivityLogService{byUserResp: &params.ListActivityLogsResponse{Total: 3}}
	h := newActivityHandler(svc, true)

	r := withCallerID(
		httptest.NewRequest(http.MethodGet, "/activities?userId="+caller.String(), nil),
		caller.String(),
	)
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, caller, svc.byUserLastID)
}

// ── input + dependency errors ────────────────────────────────────────────────

func TestActivityLogHandler_ListActivities_BadUserIDQuery_400(t *testing.T) {
	svc := &fakeActivityLogService{}
	h := newActivityHandler(svc, true)

	r := withCallerID(
		httptest.NewRequest(http.MethodGet, "/activities?userId=not-a-uuid", nil),
		uuid.New().String(),
	)
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestActivityLogHandler_ListActivities_PermServiceError_500(t *testing.T) {
	svc := &fakeActivityLogService{}
	h := newActivityHandlerWithPermErr(svc, errors.New("db down"))

	r := withCallerID(httptest.NewRequest(http.MethodGet, "/activities", nil), uuid.New().String())
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, 0, svc.byUserCalls)
	assert.Equal(t, 0, svc.allCalls)
}

func TestActivityLogHandler_ListActivities_ServiceError_500(t *testing.T) {
	svc := &fakeActivityLogService{allErr: errors.New("db down")}
	h := newActivityHandler(svc, true)

	r := withCallerID(httptest.NewRequest(http.MethodGet, "/activities", nil), uuid.New().String())
	w := httptest.NewRecorder()
	h.ListActivities(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}
