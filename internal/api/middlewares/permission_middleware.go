package middlewares

import (
	"encoding/json"
	"net/http"

	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// RequirePermission returns middleware that enforces the given "resource:action"
// permission on the wrapped handler.
//
// Short-circuit order:
//  1. If the request context's role list contains SuperAdmin, pass immediately.
//  2. Otherwise, resolve the user's permission set (cache-backed) and check
//     membership. Missing userID in context → 401. Missing permission → 403.
//
// FUTURE: project-scoped permission hook — extract a projectID from the URL
// here and call permissionService.HasProjectPermission instead when the
// `resource` matches a project-scoped prefix (e.g. "project").
func RequirePermission(permissionService service.PermissionService, resource, action string) func(http.Handler) http.Handler {
	required := resource + ":" + action

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Short-circuit for SuperAdmin without touching the cache or DB.
			for _, slug := range RolesFromContext(r.Context()) {
				if slug == models.RoleSlugSuperAdmin {
					next.ServeHTTP(w, r)
					return
				}
			}

			userIDStr := UserIDFromContext(r.Context())
			if userIDStr == "" {
				writePermissionError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "missing authentication")
				return
			}
			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				writePermissionError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "invalid user ID in token")
				return
			}

			set, err := permissionService.ResolveUserPermissions(r.Context(), userID)
			if err != nil {
				logger.Log.Errorf("RequirePermission: resolve failed for %s: %v", userID, err)
				writePermissionError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to resolve permissions")
				return
			}

			if _, all := set["*"]; all {
				next.ServeHTTP(w, r)
				return
			}
			if _, ok := set[required]; ok {
				next.ServeHTTP(w, r)
				return
			}

			writePermissionError(w, r, http.StatusForbidden, "PERMISSION_DENIED", "missing required permission: "+required)
		})
	}
}

// writePermissionError emits the standard envelope with requestId included so
// middleware errors are indistinguishable from handler-level errors on the wire.
func writePermissionError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":   false,
		"requestId": chiMiddleware.GetReqID(r.Context()),
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
