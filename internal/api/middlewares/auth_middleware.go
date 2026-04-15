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

const UserIDKey contextKey = "userID"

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

func extractBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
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
