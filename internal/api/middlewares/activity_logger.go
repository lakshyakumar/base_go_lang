package middlewares

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// activityLogWriteTimeout bounds how long we'll spend persisting a log row.
// Short and detached from the request context so a slow audit write can't
// block the user-facing response indefinitely.
const activityLogWriteTimeout = 5 * time.Second

// ActivityLogger persists one row per authenticated, state-changing HTTP
// request. Must run INSIDE the authentication middleware (chi: applied
// after AuthMiddleware in the same Use chain) so it can read UserIDKey from
// the context set by AuthMiddleware.
//
// Skipped when:
//   - method is GET/HEAD/OPTIONS (reads are not audited)
//   - no user ID in context (public/unauthenticated routes)
//
// Failures log and return — they never propagate to the client, so an audit
// outage never breaks a write.
func ActivityLogger(activityLogService service.ActivityLogService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip safe methods up front — avoid the response-writer wrap entirely.
			if isReadMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			userIDStr := UserIDFromContext(r.Context())
			if userIDStr == "" {
				return // public route — nothing to attribute.
			}
			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				logger.Log.Warnf("ActivityLogger: invalid userID %q in context: %v", userIDStr, err)
				return
			}

			in := service.RecordActivityInput{
				UserID:     userID,
				RequestID:  middleware.GetReqID(r.Context()),
				Method:     r.Method,
				Path:       r.URL.Path,
				StatusCode: ww.Status(),
				IP:         ptrOrNil(clientIP(r)),
				UserAgent:  ptrOrNil(strings.TrimSpace(r.UserAgent())),
			}

			// Detached context with a short deadline: the request's original
			// context may be cancelled as soon as the client disconnects, and
			// we still want the audit row written. The upper bound means a
			// stuck DB won't hold the middleware forever either.
			ctx, cancel := context.WithTimeout(context.Background(), activityLogWriteTimeout)
			defer cancel()
			if err := activityLogService.Record(ctx, in); err != nil {
				logger.Log.Errorf("ActivityLogger: failed to record activity: %v", err)
			}
		})
	}
}

// isReadMethod reports whether the HTTP method is a "safe" read per RFC 7231.
// TRACE is omitted on purpose — we don't expose it and it shouldn't hit the
// audit path if someone does.
func isReadMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	return false
}

func ptrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
