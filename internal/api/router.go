package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/service"
)

// RouterConfig groups the dependencies NewRouter needs.
type RouterConfig struct {
	HealthHandler      *handlers.HealthHandler
	AppConfigHandler   *handlers.AppConfigHandler
	UserHandler        *handlers.UserHandler
	AuthHandler        *handlers.AuthHandler
	RoleHandler        *handlers.RoleHandler
	CurrencyHandler    *handlers.CurrencyHandler
	ActivityLogHandler *handlers.ActivityLogHandler
	AuthMiddleware     func(http.Handler) http.Handler
	PermissionService  service.PermissionService
	GlobalLimiter      *middlewares.RateLimiter
	AuthLimiter        *middlewares.RateLimiter
	Env                string
}

// NewRouter assembles the application HTTP router and mounts all domain routes.
// Swagger UI is only mounted when env is not "production" or "prod".
func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middlewares.InjectRequestID)
	r.Use(middlewares.RequestLogger)
	r.Use(middleware.Recoverer)
	r.Use(cfg.GlobalLimiter.Middleware)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID", "API-Key"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Health endpoints stay at root — they're used by load balancers and k8s probes,
	// not part of the public API contract, and shouldn't be versioned.
	registerHealthRoutes(r, cfg.HealthHandler)

	// Versioned API surface. Add /api/v2 here when breaking changes are needed.
	r.Route("/api/v1", func(r chi.Router) {
		registerAppConfigRoutes(r, cfg.AppConfigHandler)
		registerUserRoutes(r, cfg.UserHandler, cfg.AuthMiddleware, cfg.PermissionService)
		registerAuthRoutes(r, cfg.AuthHandler, cfg.UserHandler, cfg.AuthMiddleware, cfg.AuthLimiter)
		registerRoleRoutes(r, cfg.RoleHandler, cfg.AuthMiddleware, cfg.PermissionService)
		registerCurrencyRoutes(r, cfg.CurrencyHandler, cfg.AuthMiddleware)
		registerActivityLogRoutes(r, cfg.ActivityLogHandler, cfg.AuthMiddleware)
	})

	if cfg.Env != "production" && cfg.Env != "prod" {
		// Redirect /swagger to /swagger/index.html so the UI loads at the short URL.
		r.Get("/swagger", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently).ServeHTTP)
		r.Get("/swagger/", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently).ServeHTTP)
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
			// Collapse every tag and operation on load. Default is "list"
			// (tags expanded, operations collapsed). "none" = everything collapsed.
			httpSwagger.DocExpansion("none"),
			// Keep the Authorize dialog's state across page reloads so the
			// developer doesn't have to re-paste the access token every time.
			httpSwagger.PersistAuthorization(true),
			// Send cookies with same-origin requests. Required for the
			// /auth/refresh endpoint, which reads the HttpOnly refresh cookie.
			httpSwagger.UIConfig(map[string]string{
				"withCredentials": "true",
			}),
		))
	}

	return r
}
