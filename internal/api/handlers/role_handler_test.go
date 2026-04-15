package handlers_test

import (
	"bytes"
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
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── fakes ────────────────────────────────────────────────────────────────────

type fakeRoleService struct {
	listResp         *params.ListRolesResponse
	listErr          error
	getResp          *params.RoleResponse
	getErr           error
	createResp       *params.RoleResponse
	createErr        error
	updateResp       *params.RoleResponse
	updateErr        error
	deleteErr        error
	enableErr        error
	disableErr       error
	assignErr        error
	revokeErr        error
	assignDefaultErr error
}

func (f *fakeRoleService) CreateRole(_ context.Context, _ *params.CreateRoleRequest) (*params.RoleResponse, error) {
	return f.createResp, f.createErr
}
func (f *fakeRoleService) GetRole(_ context.Context, _ string) (*params.RoleResponse, error) {
	return f.getResp, f.getErr
}
func (f *fakeRoleService) ListRoles(_ context.Context, _ params.PaginationConditions) (*params.ListRolesResponse, error) {
	return f.listResp, f.listErr
}
func (f *fakeRoleService) UpdateRole(_ context.Context, _ string, _ *params.UpdateRoleRequest) (*params.RoleResponse, error) {
	return f.updateResp, f.updateErr
}
func (f *fakeRoleService) DeleteRole(_ context.Context, _ string) error {
	return f.deleteErr
}
func (f *fakeRoleService) EnableRole(_ context.Context, _ string) error  { return f.enableErr }
func (f *fakeRoleService) DisableRole(_ context.Context, _ string) error { return f.disableErr }
func (f *fakeRoleService) AssignRoleToUser(_ context.Context, _, _ uuid.UUID, _ *uuid.UUID) error {
	return f.assignErr
}
func (f *fakeRoleService) RevokeRoleFromUser(_ context.Context, _, _ uuid.UUID) error {
	return f.revokeErr
}
func (f *fakeRoleService) AssignDefaultRole(_ context.Context, _ uuid.UUID) error {
	return f.assignDefaultErr
}
func (f *fakeRoleService) GetRoleSlugsForUser(_ context.Context, _ uuid.UUID) ([]string, error) {
	return nil, nil
}
func (f *fakeRoleService) ApplyConfigToggles(_ context.Context) error { return nil }
func (f *fakeRoleService) SeedSystemRoles(_ context.Context) error    { return nil }

type fakeRolePermissionService struct {
	listResp    *params.ListPermissionsResponse
	listErr     error
	resolveResp service.PermissionSet
	resolveErr  error
	rolesResp   []string
}

func (f *fakeRolePermissionService) RegisterAll(_ context.Context, _ []repository.PermissionSeed) error {
	return nil
}
func (f *fakeRolePermissionService) GetRoleSlugsForUser(_ context.Context, _ uuid.UUID) ([]string, error) {
	return f.rolesResp, nil
}
func (f *fakeRolePermissionService) ResolveUserPermissions(_ context.Context, _ uuid.UUID) (service.PermissionSet, error) {
	return f.resolveResp, f.resolveErr
}
func (f *fakeRolePermissionService) HasPermission(_ context.Context, _ uuid.UUID, _, _ string) (bool, error) {
	return false, nil
}
func (f *fakeRolePermissionService) ListAll(_ context.Context, _ params.PaginationConditions) (*params.ListPermissionsResponse, error) {
	return f.listResp, f.listErr
}
func (f *fakeRolePermissionService) Cache() service.PermissionCache { return nil }

// ── helpers ──────────────────────────────────────────────────────────────────

func roleHandler(rsvc *fakeRoleService, psvc *fakeRolePermissionService) *handlers.RoleHandler {
	if psvc == nil {
		psvc = &fakeRolePermissionService{}
	}
	return handlers.NewRoleHandler(rsvc, psvc)
}

func withChiPath(r *http.Request, k, v string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(k, v)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// ── tests ────────────────────────────────────────────────────────────────────

func TestRoleHandler_ListRoles_OK(t *testing.T) {
	h := roleHandler(&fakeRoleService{listResp: &params.ListRolesResponse{Total: 0}}, nil)

	r := httptest.NewRequest(http.MethodGet, "/roles", nil)
	w := httptest.NewRecorder()
	h.ListRoles(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRoleHandler_ListRoles_500(t *testing.T) {
	h := roleHandler(&fakeRoleService{listErr: errors.New("db down")}, nil)

	r := httptest.NewRequest(http.MethodGet, "/roles", nil)
	w := httptest.NewRecorder()
	h.ListRoles(w, r)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestRoleHandler_CreateRole_201(t *testing.T) {
	h := roleHandler(&fakeRoleService{createResp: &params.RoleResponse{Slug: "editor"}}, nil)

	body, _ := json.Marshal(map[string]any{"slug": "editor", "name": "Editor"})
	r := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateRole(w, r)

	require.Equal(t, http.StatusCreated, w.Code)
}

func TestRoleHandler_CreateRole_409_DuplicateSlug(t *testing.T) {
	h := roleHandler(&fakeRoleService{createErr: repository.ErrRoleSlugExists}, nil)

	body, _ := json.Marshal(map[string]any{"slug": "editor", "name": "Editor"})
	r := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateRole(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestRoleHandler_CreateRole_400_UnknownPermission(t *testing.T) {
	h := roleHandler(&fakeRoleService{createErr: service.ErrUnknownPermission}, nil)

	body, _ := json.Marshal(map[string]any{"slug": "editor", "name": "Editor"})
	r := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateRole(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoleHandler_CreateRole_ValidationError(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, nil)

	body, _ := json.Marshal(map[string]any{"slug": "x"}) // missing name, slug too short
	r := httptest.NewRequest(http.MethodPost, "/roles", bytes.NewBuffer(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateRole(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoleHandler_GetRole_200(t *testing.T) {
	h := roleHandler(&fakeRoleService{getResp: &params.RoleResponse{Slug: "editor"}}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodGet, "/roles/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.GetRole(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRoleHandler_GetRole_404(t *testing.T) {
	h := roleHandler(&fakeRoleService{getErr: repository.ErrRoleNotFound}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodGet, "/roles/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.GetRole(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestRoleHandler_DeleteRole_200(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodDelete, "/roles/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.DeleteRole(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRoleHandler_DeleteRole_403_System(t *testing.T) {
	h := roleHandler(&fakeRoleService{deleteErr: service.ErrCannotModifySystemRole}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodDelete, "/roles/x", nil), "id", "x")
	w := httptest.NewRecorder()
	h.DeleteRole(w, r)

	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestRoleHandler_EnableRole_OK(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodPost, "/roles/x/enable", nil), "id", "x")
	w := httptest.NewRecorder()
	h.EnableRole(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRoleHandler_DisableRole_403_DefaultUser(t *testing.T) {
	h := roleHandler(&fakeRoleService{disableErr: service.ErrCannotDisableDefaultRole}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodPost, "/roles/x/disable", nil), "id", "x")
	w := httptest.NewRecorder()
	h.DisableRole(w, r)

	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestRoleHandler_AssignRole_OK(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, nil)

	uid := uuid.New()
	rid := uuid.New()
	r := httptest.NewRequest(http.MethodPost, "/users/"+uid.String()+"/roles/"+rid.String(), nil)
	r = withChiPath(r, "userId", uid.String())
	rctx := chi.RouteContext(r.Context())
	rctx.URLParams.Add("roleId", rid.String())
	w := httptest.NewRecorder()
	h.AssignRole(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRoleHandler_AssignRole_BadUserID(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, nil)

	r := withChiPath(httptest.NewRequest(http.MethodPost, "/x", nil), "userId", "not-a-uuid")
	rctx := chi.RouteContext(r.Context())
	rctx.URLParams.Add("roleId", uuid.New().String())
	w := httptest.NewRecorder()
	h.AssignRole(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRoleHandler_AssignRole_409_Duplicate(t *testing.T) {
	h := roleHandler(&fakeRoleService{assignErr: repository.ErrUserRoleExists}, nil)

	r := httptest.NewRequest(http.MethodPost, "/x", nil)
	r = withChiPath(r, "userId", uuid.New().String())
	chi.RouteContext(r.Context()).URLParams.Add("roleId", uuid.New().String())
	w := httptest.NewRecorder()
	h.AssignRole(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}

func TestRoleHandler_RevokeRole_404(t *testing.T) {
	h := roleHandler(&fakeRoleService{revokeErr: repository.ErrUserRoleNotFound}, nil)

	r := httptest.NewRequest(http.MethodDelete, "/x", nil)
	r = withChiPath(r, "userId", uuid.New().String())
	chi.RouteContext(r.Context()).URLParams.Add("roleId", uuid.New().String())
	w := httptest.NewRecorder()
	h.RevokeRole(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestRoleHandler_ListPermissions_OK(t *testing.T) {
	psvc := &fakeRolePermissionService{listResp: &params.ListPermissionsResponse{Total: 0}}
	h := roleHandler(&fakeRoleService{}, psvc)

	r := httptest.NewRequest(http.MethodGet, "/permissions", nil)
	w := httptest.NewRecorder()
	h.ListPermissions(w, r)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRoleHandler_GetMyPermissions_401_NoAuth(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, &fakeRolePermissionService{})

	r := httptest.NewRequest(http.MethodGet, "/me/permissions", nil)
	w := httptest.NewRecorder()
	h.GetMyPermissions(w, r)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRoleHandler_GetMyPermissions_OK(t *testing.T) {
	psvc := &fakeRolePermissionService{
		resolveResp: service.PermissionSet{"users:read": {}},
		rolesResp:   []string{"user"},
	}
	h := roleHandler(&fakeRoleService{}, psvc)

	uid := uuid.New().String()
	r := httptest.NewRequest(http.MethodGet, "/me/permissions", nil)
	r = r.WithContext(context.WithValue(r.Context(), middlewares.UserIDKey, uid))
	w := httptest.NewRecorder()
	h.GetMyPermissions(w, r)

	require.Equal(t, http.StatusOK, w.Code)

	var body struct {
		Success bool                           `json:"success"`
		Data    params.UserPermissionsResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.True(t, body.Success)
	assert.Equal(t, uid, body.Data.UserID)
	assert.Contains(t, body.Data.Permissions, "users:read")
}

func TestRoleHandler_GetUserPermissions_BadUUID(t *testing.T) {
	h := roleHandler(&fakeRoleService{}, &fakeRolePermissionService{})

	r := withChiPath(httptest.NewRequest(http.MethodGet, "/x", nil), "userId", "not-a-uuid")
	w := httptest.NewRecorder()
	h.GetUserPermissions(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}
