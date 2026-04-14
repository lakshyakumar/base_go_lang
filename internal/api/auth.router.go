package api

import (
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

func registerAuthRoutes(r chi.Router, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler) {
	r.Post("/auth/signup", userHandler.CreateUser)
	r.Post("/auth/login", authHandler.Login)
	r.Post("/auth/refresh", authHandler.Refresh)
	r.Post("/auth/logout", authHandler.Logout)
}
