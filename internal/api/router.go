package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
)

// RouterConfig groups the dependencies NewRouter needs.
type RouterConfig struct {
	HealthHandler    *handlers.HealthHandler
	AppConfigHandler *handlers.AppConfigHandler
	UserHandler      *handlers.UserHandler
	AuthHandler      *handlers.AuthHandler
	AuthMiddleware   func(http.Handler) http.Handler
	GlobalLimiter    *middlewares.RateLimiter
	AuthLimiter      *middlewares.RateLimiter
	Env              string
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
		registerUserRoutes(r, cfg.UserHandler)
		registerAuthRoutes(r, cfg.AuthHandler, cfg.UserHandler, cfg.AuthMiddleware, cfg.AuthLimiter)
	})

	if cfg.Env != "production" && cfg.Env != "prod" {
		// Redirect /swagger to /swagger/index.html so the UI loads at the short URL.
		r.Get("/swagger", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently).ServeHTTP)
		r.Get("/swagger/", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently).ServeHTTP)
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
	}

	return r
}
