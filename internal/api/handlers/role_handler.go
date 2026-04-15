package handlers

import (
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// RoleHandler handles role CRUD + role↔user assignment + self-service endpoints.
type RoleHandler struct {
	roleService       service.RoleService
	permissionService service.PermissionService
}

// NewRoleHandler returns a RoleHandler.
func NewRoleHandler(roleService service.RoleService, permissionService service.PermissionService) *RoleHandler {
	return &RoleHandler{
		roleService:       roleService,
		permissionService: permissionService,
	}
}

// ── Role CRUD ─────────────────────────────────────────────────────────────────

// ListRoles godoc
//
//	@Summary		List roles
//	@Tags			roles
//	@Produce		json
//	@Success		200	{object}	params.ListRolesResponse
//	@Security	BearerAuth
//	@Router			/roles [get]
func (h *RoleHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	p := params.ParseFromQuery(r)
	resp, err := h.roleService.ListRoles(r.Context(), p)
	if err != nil {
		logger.Log.Errorf("RoleHandler -> ListRoles: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list roles")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// CreateRole godoc
//
//	@Summary		Create a role
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			body	body	params.CreateRoleRequest	true	"Role payload"
//	@Success		201		{object}	params.RoleResponse
//	@Security	BearerAuth
//	@Router			/roles [post]
func (h *RoleHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req params.CreateRoleRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	resp, err := h.roleService.CreateRole(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoleSlugExists):
			writeError(w, r, http.StatusConflict, "CONFLICT", "a role with this slug already exists")
		case errors.Is(err, service.ErrUnknownPermission):
			writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		default:
			logger.Log.Errorf("RoleHandler -> CreateRole: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create role")
		}
		return
	}
	writeSuccess(w, r, http.StatusCreated, resp)
}

// GetRole godoc
//
//	@Summary		Get a role by ID
//	@Tags			roles
//	@Produce		json
//	@Param			id	path		string	true	"Role UUID"
//	@Success		200	{object}	params.RoleResponse
//	@Security	BearerAuth
//	@Router			/roles/{id} [get]
func (h *RoleHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.roleService.GetRole(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrRoleNotFound) {
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "role not found")
			return
		}
		logger.Log.Errorf("RoleHandler -> GetRole: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to fetch role")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// UpdateRole godoc
//
//	@Summary		Update a role
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@Param			id		path	string						true	"Role UUID"
//	@Param			body	body	params.UpdateRoleRequest	true	"Patch"
//	@Success		200		{object}	params.RoleResponse
//	@Security	BearerAuth
//	@Router			/roles/{id} [put]
func (h *RoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req params.UpdateRoleRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeValidationError(w, r, err)
		return
	}

	resp, err := h.roleService.UpdateRole(r.Context(), id, &req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRoleNotFound):
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "role not found")
		case errors.Is(err, service.ErrCannotModifySystemRole):
			writeError(w, r, http.StatusForbidden, "FORBIDDEN", "system roles cannot be modified")
		case errors.Is(err, service.ErrUnknownPermission):
			writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		default:
			logger.Log.Errorf("RoleHandler -> UpdateRole: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to update role")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// DeleteRole godoc
//
//	@Summary		Delete a custom role
//	@Tags			roles
//	@Produce		json
//	@Param			id	path		string	true	"Role UUID"
//	@Success		200	{object}	map[string]string
//	@Security	BearerAuth
//	@Router			/roles/{id} [delete]
func (h *RoleHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.roleService.DeleteRole(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, repository.ErrRoleNotFound):
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "role not found")
		case errors.Is(err, service.ErrCannotModifySystemRole):
			writeError(w, r, http.StatusForbidden, "FORBIDDEN", "system roles cannot be deleted")
		default:
			logger.Log.Errorf("RoleHandler -> DeleteRole: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete role")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// EnableRole godoc
//
//	@Summary		Enable a role
//	@Tags			roles
//	@Produce		json
//	@Param			id	path		string	true	"Role UUID"
//	@Success		200	{object}	map[string]string
//	@Security	BearerAuth
//	@Router			/roles/{id}/enable [post]
func (h *RoleHandler) EnableRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.roleService.EnableRole(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrRoleNotFound) {
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "role not found")
			return
		}
		logger.Log.Errorf("RoleHandler -> EnableRole: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to enable role")
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// DisableRole godoc
//
//	@Summary		Disable a role
//	@Tags			roles
//	@Produce		json
//	@Param			id	path		string	true	"Role UUID"
//	@Success		200	{object}	map[string]string
//	@Security	BearerAuth
//	@Router			/roles/{id}/disable [post]
func (h *RoleHandler) DisableRole(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.roleService.DisableRole(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, repository.ErrRoleNotFound):
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "role not found")
		case errors.Is(err, service.ErrCannotDisableDefaultRole):
			writeError(w, r, http.StatusForbidden, "FORBIDDEN", "the default User role cannot be disabled")
		default:
			logger.Log.Errorf("RoleHandler -> DisableRole: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to disable role")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// ── Assignment ────────────────────────────────────────────────────────────────

// AssignRole godoc
//
//	@Summary		Assign a role to a user
//	@Tags			roles
//	@Produce		json
//	@Param			userId	path	string	true	"User UUID"
//	@Param			roleId	path	string	true	"Role UUID"
//	@Success		200		{object}	map[string]string
//	@Security	BearerAuth
//	@Router			/users/{userId}/roles/{roleId} [post]
func (h *RoleHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "userId must be a UUID")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "roleId"))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "roleId must be a UUID")
		return
	}

	var assignedBy *uuid.UUID
	if actor := middlewares.UserIDFromContext(r.Context()); actor != "" {
		if uid, err := uuid.Parse(actor); err == nil {
			assignedBy = &uid
		}
	}

	if err := h.roleService.AssignRoleToUser(r.Context(), userID, roleID, assignedBy); err != nil {
		switch {
		case errors.Is(err, repository.ErrRoleNotFound):
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "role not found")
		case errors.Is(err, repository.ErrUserRoleExists):
			writeError(w, r, http.StatusConflict, "CONFLICT", "user already has this role")
		default:
			logger.Log.Errorf("RoleHandler -> AssignRole: %v", err)
			writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to assign role")
		}
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// RevokeRole godoc
//
//	@Summary		Revoke a role from a user
//	@Tags			roles
//	@Produce		json
//	@Param			userId	path	string	true	"User UUID"
//	@Param			roleId	path	string	true	"Role UUID"
//	@Success		200		{object}	map[string]string
//	@Security	BearerAuth
//	@Router			/users/{userId}/roles/{roleId} [delete]
func (h *RoleHandler) RevokeRole(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "userId must be a UUID")
		return
	}
	roleID, err := uuid.Parse(chi.URLParam(r, "roleId"))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "roleId must be a UUID")
		return
	}

	if err := h.roleService.RevokeRoleFromUser(r.Context(), userID, roleID); err != nil {
		if errors.Is(err, repository.ErrUserRoleNotFound) {
			writeError(w, r, http.StatusNotFound, "NOT_FOUND", "user does not have this role")
			return
		}
		logger.Log.Errorf("RoleHandler -> RevokeRole: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to revoke role")
		return
	}
	writeSuccess(w, r, http.StatusOK, nil)
}

// ── Permission listing ────────────────────────────────────────────────────────

// ListPermissions godoc
//
//	@Summary		List all permissions
//	@Tags			permissions
//	@Produce		json
//	@Success		200	{object}	params.ListPermissionsResponse
//	@Security	BearerAuth
//	@Router			/permissions [get]
func (h *RoleHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	p := params.ParseFromQuery(r)
	resp, err := h.permissionService.ListAll(r.Context(), p)
	if err != nil {
		logger.Log.Errorf("RoleHandler -> ListPermissions: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list permissions")
		return
	}
	writeSuccess(w, r, http.StatusOK, resp)
}

// ── Self-service endpoints ────────────────────────────────────────────────────

// GetMyPermissions godoc
//
//	@Summary		Get current user's effective permissions
//	@Tags			me
//	@Produce		json
//	@Success		200	{object}	params.UserPermissionsResponse
//	@Security	BearerAuth
//	@Router			/me/permissions [get]
func (h *RoleHandler) GetMyPermissions(w http.ResponseWriter, r *http.Request) {
	userIDStr := middlewares.UserIDFromContext(r.Context())
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "missing authentication")
		return
	}

	set, err := h.permissionService.ResolveUserPermissions(r.Context(), userID)
	if err != nil {
		logger.Log.Errorf("RoleHandler -> GetMyPermissions: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to resolve permissions")
		return
	}
	roles, _ := h.permissionService.GetRoleSlugsForUser(r.Context(), userID)

	writeSuccess(w, r, http.StatusOK, params.UserPermissionsResponse{
		UserID:      userIDStr,
		Roles:       roles,
		Permissions: set.Slice(),
	})
}

// GetUserPermissions godoc
//
//	@Summary		Get a specific user's effective permissions
//	@Tags			users
//	@Produce		json
//	@Param			userId	path		string	true	"User UUID"
//	@Success		200		{object}	params.UserPermissionsResponse
//	@Security	BearerAuth
//	@Router			/users/{userId}/permissions [get]
func (h *RoleHandler) GetUserPermissions(w http.ResponseWriter, r *http.Request) {
	userID, err := uuid.Parse(chi.URLParam(r, "userId"))
	if err != nil {
		writeError(w, r, http.StatusBadRequest, "BAD_REQUEST", "userId must be a UUID")
		return
	}

	set, err := h.permissionService.ResolveUserPermissions(r.Context(), userID)
	if err != nil {
		logger.Log.Errorf("RoleHandler -> GetUserPermissions: %v", err)
		writeError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to resolve permissions")
		return
	}
	roles, _ := h.permissionService.GetRoleSlugsForUser(r.Context(), userID)

	writeSuccess(w, r, http.StatusOK, params.UserPermissionsResponse{
		UserID:      userID.String(),
		Roles:       roles,
		Permissions: set.Slice(),
	})
}
