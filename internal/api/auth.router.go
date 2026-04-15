package api

import (
	"net/http"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/go-chi/chi/v5"
)

func registerAuthRoutes(r chi.Router, authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler, authMW func(http.Handler) http.Handler, authLimiter *middlewares.RateLimiter) {
	// Public auth routes — stricter rate limit to prevent brute force.
	r.Group(func(r chi.Router) {
		r.Use(authLimiter.Middleware)
		r.Post("/auth/signup", userHandler.CreateUser)
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/verify-login-otp", authHandler.VerifyLoginOTP)
		r.Post("/auth/refresh", authHandler.Refresh)
		r.Post("/auth/logout", authHandler.Logout)
		r.Post("/auth/forgot-password", authHandler.ForgotPassword)
		r.Get("/auth/validate-reset-token/{token}", authHandler.ValidateResetToken)
		r.Post("/auth/reset-password", authHandler.ResetPassword)
		r.Get("/auth/verify-email/{token}", authHandler.VerifyEmail)
	})

	// Authenticated auth routes
	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Post("/auth/change-password", authHandler.ChangePassword)
	})
}
