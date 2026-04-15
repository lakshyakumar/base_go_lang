package middlewares_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakePermissionService satisfies service.PermissionService for the middleware tests.
type fakePermissionService struct {
	resolveResp service.PermissionSet
	resolveErr  error
}

func (f *fakePermissionService) RegisterAll(_ context.Context, _ []repository.PermissionSeed) error {
	return nil
}
func (f *fakePermissionService) GetRoleSlugsForUser(_ context.Context, _ uuid.UUID) ([]string, error) {
	return nil, nil
}
func (f *fakePermissionService) ResolveUserPermissions(_ context.Context, _ uuid.UUID) (service.PermissionSet, error) {
	return f.resolveResp, f.resolveErr
}
func (f *fakePermissionService) HasPermission(_ context.Context, _ uuid.UUID, _, _ string) (bool, error) {
	return false, nil
}
func (f *fakePermissionService) ListAll(_ context.Context, _ params.PaginationConditions) (*params.ListPermissionsResponse, error) {
	return nil, nil
}
func (f *fakePermissionService) Cache() service.PermissionCache { return nil }

// nextHandler records when it was called so tests can assert pass-through.
type nextHandler struct {
	called bool
}

func (n *nextHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	n.called = true
	w.WriteHeader(http.StatusOK)
}

func ctxWith(uid string, roles []string) context.Context {
	ctx := context.Background()
	if uid != "" {
		ctx = context.WithValue(ctx, middlewares.UserIDKey, uid)
	}
	if roles != nil {
		ctx = context.WithValue(ctx, middlewares.RolesKey, roles)
	}
	return ctx
}

func TestRequirePermission_SuperAdminBypass(t *testing.T) {
	// A SuperAdmin should pass without the cache or DB being touched. We assert
	// that by giving the fake an error — if the middleware queried it, the test
	// would fail.
	pSvc := &fakePermissionService{resolveErr: errors.New("should not be called")}
	next := &nextHandler{}

	h := middlewares.RequirePermission(pSvc, "anything", "atall")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith(uuid.New().String(), []string{"superadmin"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.True(t, next.called)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequirePermission_GrantedByPermission(t *testing.T) {
	pSvc := &fakePermissionService{resolveResp: service.PermissionSet{"users:list": {}}}
	next := &nextHandler{}

	h := middlewares.RequirePermission(pSvc, "users", "list")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith(uuid.New().String(), []string{"editor"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.True(t, next.called)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRequirePermission_GrantedByWildcardSentinel(t *testing.T) {
	// Cached PermissionSet may contain "*" to denote SuperAdmin. The middleware
	// must honour that even if the JWT roles claim missed the slug bypass.
	pSvc := &fakePermissionService{resolveResp: service.PermissionSet{"*": {}}}
	next := &nextHandler{}

	h := middlewares.RequirePermission(pSvc, "anything", "atall")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith(uuid.New().String(), []string{"editor"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.True(t, next.called)
}

func TestRequirePermission_DeniedReturns403(t *testing.T) {
	pSvc := &fakePermissionService{resolveResp: service.PermissionSet{"reports:view": {}}}
	next := &nextHandler{}

	h := middlewares.RequirePermission(pSvc, "users", "delete")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith(uuid.New().String(), []string{"editor"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.False(t, next.called)
	require.Equal(t, http.StatusForbidden, w.Code)

	var body struct {
		Success bool `json:"success"`
		Error   struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.False(t, body.Success)
	assert.Equal(t, "PERMISSION_DENIED", body.Error.Code)
}

func TestRequirePermission_MissingUserIDReturns401(t *testing.T) {
	pSvc := &fakePermissionService{}
	next := &nextHandler{}
	h := middlewares.RequirePermission(pSvc, "users", "list")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith("", []string{"editor"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.False(t, next.called)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequirePermission_InvalidUserIDReturns401(t *testing.T) {
	pSvc := &fakePermissionService{}
	next := &nextHandler{}
	h := middlewares.RequirePermission(pSvc, "users", "list")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith("not-a-uuid", []string{"editor"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.False(t, next.called)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRequirePermission_ResolveErrorReturns500(t *testing.T) {
	pSvc := &fakePermissionService{resolveErr: errors.New("db down")}
	next := &nextHandler{}
	h := middlewares.RequirePermission(pSvc, "users", "list")(next)

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(ctxWith(uuid.New().String(), []string{"editor"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.False(t, next.called)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestRolesFromContext_Empty(t *testing.T) {
	got := middlewares.RolesFromContext(context.Background())
	assert.Nil(t, got)
}

func TestRolesFromContext_WithValue(t *testing.T) {
	ctx := context.WithValue(context.Background(), middlewares.RolesKey, []string{"a", "b"})
	got := middlewares.RolesFromContext(ctx)
	assert.Equal(t, []string{"a", "b"}, got)
}
