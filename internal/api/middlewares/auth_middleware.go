package middlewares

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/base_go_lang/backend/internal/service"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDKey contextKey = "userID"
	RolesKey  contextKey = "roles"
)

// AuthMiddleware validates the Bearer access token.
// On jwt.ErrTokenExpired it silently attempts a refresh using the HttpOnly
// refresh cookie. Any other JWT error returns 401 immediately — forged or
// malformed tokens are never auto-healed.
func AuthMiddleware(authSvc service.AuthService, jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw := extractBearerToken(r)
			if raw == "" {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"missing access token"}}`, http.StatusUnauthorized)
				return
			}

			claims, err := parseAccessToken(raw, jwtSecret)
			if err != nil {
				// Only silently refresh on expiry — never on bad signature or malformed token.
				if errors.Is(err, jwt.ErrTokenExpired) {
					resp, refreshErr := authSvc.Refresh(r.Context(), w, r)
					if refreshErr != nil {
						http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"session expired"}}`, http.StatusUnauthorized)
						return
					}
					// Re-parse the new access token to get the userID for the context.
					claims, err = parseAccessToken(resp.AccessToken, jwtSecret)
					if err != nil {
						http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"session expired"}}`, http.StatusUnauthorized)
						return
					}
				} else {
					http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"invalid access token"}}`, http.StatusUnauthorized)
					return
				}
			}

			userID, ok := claims["sub"].(string)
			if !ok || userID == "" {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"invalid token claims"}}`, http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, RolesKey, rolesFromClaims(claims))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserIDFromContext retrieves the authenticated user's ID from the request context.
// Returns an empty string when the middleware has not run.
func UserIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(UserIDKey).(string)
	return id
}

// RolesFromContext returns the role slugs carried in the JWT's `roles` claim.
// Returns nil when AuthMiddleware has not run or the claim was absent.
func RolesFromContext(ctx context.Context) []string {
	r, _ := ctx.Value(RolesKey).([]string)
	return r
}

// rolesFromClaims extracts the `roles` JWT claim as a string slice.
// JWTs deserialise arrays as []any, so each element is asserted individually.
// Missing/malformed claim → empty slice (not an error — older tokens pre-dating
// the roles claim should still authenticate; they just won't pass any
// RequirePermission check).
func rolesFromClaims(claims jwt.MapClaims) []string {
	raw, ok := claims["roles"].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// extractBearerToken reads the Authorization header. Accepts either
//
//	Authorization: Bearer <token>   (RFC 6750 canonical form)
//	Authorization: <token>          (common when pasted from Swagger UI's Authorize dialog)
//
// The scheme prefix is matched case-insensitively. Returns "" when the header
// is missing entirely.
func extractBearerToken(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if auth == "" {
		return ""
	}
	// Strip an optional "Bearer " / "bearer " / "BEARER " prefix.
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return auth
}

func parseAccessToken(raw string, secret []byte) (jwt.MapClaims, error) {
	token, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenSignatureInvalid
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}
