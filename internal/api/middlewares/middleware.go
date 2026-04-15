// Package middlewares contains custom HTTP middleware for the API.
// chi's built-in middleware (RequestID, RealIP, Logger, Recoverer) is wired
// directly in the router. Add domain-specific middleware here.
package middlewares

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// LowercaseMiddleware returns middleware that lowercases the values of the
// specified JSON body fields before passing the request downstream.
//
// Only top-level string fields are normalised; nested objects, arrays, and
// non-string values are left untouched. Requests with no body or a non-JSON
// content type are passed through unchanged.
//
// Usage — apply per-route or per-group:
//
//	r.With(middlewares.LowercaseMiddleware(map[string]bool{
//	    "email":    true,
//	    "currency": true,
//	})).Post("/users", handler)
func LowercaseMiddleware(fields map[string]bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			buf, err := io.ReadAll(r.Body)
			if err != nil {
				writeMiddlewareError(w, http.StatusBadRequest, "INVALID_REQUEST_BODY", "failed to read request body")
				return
			}
			// Restore the body so downstream handlers can read it.
			r.Body = io.NopCloser(bytes.NewBuffer(buf))

			// No body — nothing to normalise.
			if len(buf) == 0 {
				next.ServeHTTP(w, r)
				return
			}

			var data interface{}
			if err := json.Unmarshal(buf, &data); err != nil {
				writeMiddlewareError(w, http.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
				return
			}

			// Only top-level maps are processed; arrays and scalar roots are passed through.
			if dataMap, ok := data.(map[string]interface{}); ok {
				for key, val := range dataMap {
					if shouldLower, exists := fields[key]; exists && shouldLower {
						if strVal, ok := val.(string); ok {
							dataMap[key] = strings.ToLower(strVal)
						}
					}
				}
				modified, err := json.Marshal(dataMap)
				if err != nil {
					writeMiddlewareError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to process request body")
					return
				}
				r.Body = io.NopCloser(bytes.NewBuffer(modified))
				r.ContentLength = int64(len(modified))
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeMiddlewareError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"error":   map[string]string{"code": code, "message": message},
	})
}
