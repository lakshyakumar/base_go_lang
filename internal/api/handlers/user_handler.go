package handlers

import (
	"errors"
	"net/http"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/base_go_lang/backend/pkg/logger"
	"github.com/go-chi/chi/v5"
)

// UserHandler handles HTTP requests for the user domain.
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler returns a UserHandler wired to the given service.
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// CreateUser godoc
//
//	@Summary		Create a new user
//	@Description	Registers a new user account. Returns the user and a temporary email verification token.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			body	body		params.CreateUserRequest	true	"User registration payload"
//	@Success		201		{object}	params.CreateUserResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		409		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/auth/signup [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req params.CreateUserRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("VALIDATION_ERROR", err.Error()))
		return
	}

	resp, err := h.userService.CreateUser(r.Context(), &req)
	if err != nil {
		if errors.Is(err, repository.ErrEmailAlreadyExists) {
			writeJSON(w, http.StatusConflict, errorBody("CONFLICT", "email already registered"))
			return
		}
		logger.Log.Errorf("UserHandler -> CreateUser: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to create user"))
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

// GetUser godoc
//
//	@Summary		Get user by ID
//	@Description	Returns a single live user by UUID.
//	@Tags			users
//	@Produce		json
//	@Param			id	path		string	true	"User UUID"
//	@Success		200	{object}	params.UserResponse
//	@Failure		404	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.userService.GetUser(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, errorBody("NOT_FOUND", "user not found"))
			return
		}
		logger.Log.Errorf("UserHandler -> GetUser: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to get user"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GetUsers godoc
//
//	@Summary		List users
//	@Description	Returns a paginated list of live (non-deleted) users.
//	@Tags			users
//	@Produce		json
//	@Param			page	query		int	false	"Page number (default 1)"
//	@Param			limit	query		int	false	"Page size (default 20, max 100)"
//	@Success		200		{object}	params.GetUsersResponse
//	@Failure		500		{object}	map[string]string
//	@Router			/users [get]
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	p := params.ParseFromQuery(r)
	resp, err := h.userService.GetUsers(r.Context(), p)
	if err != nil {
		logger.Log.Errorf("UserHandler -> GetUsers: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to list users"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// UpdateUser godoc
//
//	@Summary		Update user
//	@Description	Updates mutable user fields (firstName, lastName, phone, timezone).
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string						true	"User UUID"
//	@Param			body	body		params.UpdateUserRequest	true	"Fields to update"
//	@Success		200		{object}	params.UserResponse
//	@Failure		400		{object}	map[string]string
//	@Failure		404		{object}	map[string]string
//	@Failure		500		{object}	map[string]string
//	@Router			/users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req params.UpdateUserRequest
	if err := validators.BindAndValidate(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("VALIDATION_ERROR", err.Error()))
		return
	}

	resp, err := h.userService.UpdateUser(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, errorBody("NOT_FOUND", "user not found"))
			return
		}
		logger.Log.Errorf("UserHandler -> UpdateUser: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to update user"))
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// DeleteUser godoc
//
//	@Summary		Delete user (soft delete)
//	@Description	Soft-deletes a user by setting deleted_at and status=deleted.
//	@Tags			users
//	@Produce		json
//	@Param			id	path	string	true	"User UUID"
//	@Success		204	"No Content"
//	@Failure		404	{object}	map[string]string
//	@Failure		500	{object}	map[string]string
//	@Router			/users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.userService.DeleteUser(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, errorBody("NOT_FOUND", "user not found"))
			return
		}
		logger.Log.Errorf("UserHandler -> DeleteUser: %v", err)
		writeJSON(w, http.StatusInternalServerError, errorBody("INTERNAL_ERROR", "failed to delete user"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
