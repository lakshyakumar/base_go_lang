package service

import (
	"context"

	"github.com/base_go_lang/backend/internal/api/params"
)

// UserService manages CRUD operations for the user domain.
type UserService interface {
	// CreateUser registers a new user. Returns ErrEmailAlreadyExists on duplicate.
	// Also generates an email verification token returned in the response.
	// TODO: deliver verification token via email — mailing service pending.
	CreateUser(ctx context.Context, req *params.CreateUserRequest) (*params.CreateUserResponse, error)

	// GetUser returns the live user with the given UUID string.
	// Returns ErrUserNotFound for missing or soft-deleted users.
	GetUser(ctx context.Context, id string) (*params.UserResponse, error)

	// GetUsers returns a paginated, filtered list of live users.
	GetUsers(ctx context.Context, p params.PaginationConditions) (*params.GetUsersResponse, error)

	// UpdateUser applies updatable fields (first_name, last_name, phone, timezone).
	// Returns ErrUserNotFound for missing or soft-deleted users.
	UpdateUser(ctx context.Context, id string, req *params.UpdateUserRequest) (*params.UserResponse, error)

	// DeleteUser soft-deletes the user (sets deleted_at, status=deleted).
	// Returns ErrUserNotFound for missing or already-deleted users.
	DeleteUser(ctx context.Context, id string) error
}
