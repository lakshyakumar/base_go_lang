package api

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

// registerRoleRoutes mounts every role/permission endpoint behind AuthMiddleware.
// Each route declares its required permission via RequirePermission so the
// permission gate is visible at the route table — no scattered checks inside
// handlers.
func registerRoleRoutes(
	r chi.Router,
	roleHandler *handlers.RoleHandler,
	authMW func(http.Handler) http.Handler,
	permissionService service.PermissionService,
) {
	r.Group(func(r chi.Router) {
		r.Use(authMW)

		// Role CRUD
		r.With(middlewares.RequirePermission(permissionService, "roles", "list")).
			Get("/roles", roleHandler.ListRoles)
		r.With(middlewares.RequirePermission(permissionService, "roles", "create")).
			Post("/roles", roleHandler.CreateRole)
		r.With(middlewares.RequirePermission(permissionService, "roles", "list")).
			Get("/roles/{id}", roleHandler.GetRole)
		r.With(middlewares.RequirePermission(permissionService, "roles", "edit")).
			Put("/roles/{id}", roleHandler.UpdateRole)
		r.With(middlewares.RequirePermission(permissionService, "roles", "delete")).
			Delete("/roles/{id}", roleHandler.DeleteRole)
		r.With(middlewares.RequirePermission(permissionService, "roles", "edit")).
			Post("/roles/{id}/enable", roleHandler.EnableRole)
		r.With(middlewares.RequirePermission(permissionService, "roles", "edit")).
			Post("/roles/{id}/disable", roleHandler.DisableRole)

		// User-role assignment
		r.With(middlewares.RequirePermission(permissionService, "roles", "assign")).
			Post("/users/{userId}/roles/{roleId}", roleHandler.AssignRole)
		r.With(middlewares.RequirePermission(permissionService, "roles", "assign")).
			Delete("/users/{userId}/roles/{roleId}", roleHandler.RevokeRole)
		r.With(middlewares.RequirePermission(permissionService, "users", "read")).
			Get("/users/{userId}/permissions", roleHandler.GetUserPermissions)

		// Permissions catalogue
		r.With(middlewares.RequirePermission(permissionService, "permissions", "list")).
			Get("/permissions", roleHandler.ListPermissions)

		// Self-service — any authenticated user can read their own.
		r.Get("/me/permissions", roleHandler.GetMyPermissions)
	})
}
