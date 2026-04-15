package middlewares

import (
	"net/http"

	"github.com/base_go_lang/backend/pkg/logger"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

// InjectRequestID copies the chi-generated request ID into the logger context
// so that service and repository layers can call logger.FromContext(ctx) and
// automatically include the request ID in their log entries.
func InjectRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := chiMiddleware.GetReqID(r.Context())
		ctx := logger.WithRequestID(r.Context(), reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
