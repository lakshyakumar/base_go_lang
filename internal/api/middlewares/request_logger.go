package middlewares

import (
	"net/http"
	"time"

	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5/middleware"
)

// RequestLogger is a chi-compatible middleware that logs every request with
// its request ID, method, path, status, and duration. It replaces chi's
// built-in middleware.Logger so that request IDs appear in all log lines.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		reqID := middleware.GetReqID(r.Context())

		next.ServeHTTP(ww, r)

		logger.Log.WithField("requestId", reqID).Infof(
			"%s %s %d %s",
			r.Method,
			r.RequestURI,
			ww.Status(),
			time.Since(start).Round(time.Millisecond),
		)
	})
}
