package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/base_go_lang/backend/internal/api/handlers"
)

// NewRouter assembles the application HTTP router and mounts all domain routes.
// Swagger UI is only mounted when env is not "production" or "prod".
func NewRouter(
	healthHandler *handlers.HealthHandler,
	appConfigHandler *handlers.AppConfigHandler,
	userHandler *handlers.UserHandler,
	authHandler *handlers.AuthHandler,
	env string,
) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID", "API-Key"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	registerHealthRoutes(r, healthHandler)
	registerAppConfigRoutes(r, appConfigHandler)
	registerUserRoutes(r, userHandler)
	registerAuthRoutes(r, authHandler, userHandler)

	// Swagger UI — only available in non-production environments.
	// Set ENV=production or ENV=prod to disable.
	// Access at: http://localhost:<PORT>/swagger/index.html
	if env != "production" && env != "prod" {
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
	}

	return r
}
