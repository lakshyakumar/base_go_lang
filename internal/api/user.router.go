package api

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/go-chi/chi/v5"
)

// registerUserRoutes mounts user CRUD endpoints. All routes require auth and
// declare an explicit `RequirePermission` so the gate is visible at the route
// table — handlers don't repeat the check.
//
// GET /users/{id} is intentionally permission-gated even though users may want
// to read their own profile. The handler can short-circuit that case if needed
// (a self-read endpoint would live at /me/profile, separately).
func registerUserRoutes(
	r chi.Router,
	h *handlers.UserHandler,
	authMW func(http.Handler) http.Handler,
	permissionService service.PermissionService,
) {
	r.Group(func(r chi.Router) {
		r.Use(authMW)

		r.With(middlewares.RequirePermission(permissionService, "users", "list")).
			Get("/users", h.GetUsers)
		r.With(middlewares.RequirePermission(permissionService, "users", "read")).
			Get("/users/{id}", h.GetUser)
		r.With(middlewares.RequirePermission(permissionService, "users", "update")).
			Put("/users/{id}", h.UpdateUser)
		r.With(middlewares.RequirePermission(permissionService, "users", "delete")).
			Delete("/users/{id}", h.DeleteUser)
	})
}
