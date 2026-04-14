package api

import (
	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/go-chi/chi/v5"
)

func registerUserRoutes(r chi.Router, h *handlers.UserHandler) {
	r.Get("/users", h.GetUsers)
	r.Get("/users/{id}", h.GetUser)
	r.Put("/users/{id}", h.UpdateUser)
	r.Delete("/users/{id}", h.DeleteUser)
}
