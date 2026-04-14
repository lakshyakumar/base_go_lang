package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/models"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── fakes ─────────────────────────────────────────────────────────────────────

type fakeUserRepo struct {
	user        *models.User
	users       []models.User
	total       int64
	createErr   error
	getByIDErr  error
	getByEmail  *models.User
	getEmailErr error
	updateErr   error
	deleteErr   error
}

func (f *fakeUserRepo) CreateUser(_ context.Context, u *models.User) error {
	if f.createErr != nil {
		return f.createErr
	}
	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()
	return nil
}
func (f *fakeUserRepo) GetUserByID(_ context.Context, _ uuid.UUID) (*models.User, error) {
	return f.user, f.getByIDErr
}
func (f *fakeUserRepo) GetUserByEmail(_ context.Context, _ string) (*models.User, error) {
	return f.getByEmail, f.getEmailErr
}
func (f *fakeUserRepo) GetUsers(_ context.Context, _ params.PaginationConditions) ([]models.User, int64, error) {
	return f.users, f.total, nil
}
func (f *fakeUserRepo) UpdateUser(_ context.Context, _ *models.User) error { return f.updateErr }
func (f *fakeUserRepo) SoftDeleteUser(_ context.Context, _ uuid.UUID) error {
	return f.deleteErr
}
func (f *fakeUserRepo) UpdateLoginSuccess(_ context.Context, _ uuid.UUID) error { return nil }
func (f *fakeUserRepo) IncrementFailedLoginAttempts(_ context.Context, _ uuid.UUID) error {
	return nil
}

type fakeUserTokenRepo struct {
	createErr error
}

func (f *fakeUserTokenRepo) CreateUserToken(_ context.Context, _ *models.UserToken) error {
	return f.createErr
}
func (f *fakeUserTokenRepo) GetUserTokenByHash(_ context.Context, _ string) (*models.UserToken, error) {
	return nil, repository.ErrUserTokenNotFound
}
func (f *fakeUserTokenRepo) MarkUserTokenUsed(_ context.Context, _ uuid.UUID) error { return nil }
func (f *fakeUserTokenRepo) DeleteExpiredUserTokens(_ context.Context) error        { return nil }

// ── helpers ───────────────────────────────────────────────────────────────────

func newUserService(ur *fakeUserRepo, tr *fakeUserTokenRepo) service.UserService {
	return service.NewUserService(ur, tr)
}

func sampleUser() *models.User {
	u := &models.User{
		BaseModel: models.NewBaseModel(),
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Status:    "active",
		Role:      "user",
		UserType:  "user",
		Timezone:  "UTC",
	}
	u.BaseModel.CreatedAt = time.Now()
	u.BaseModel.UpdatedAt = time.Now()
	return u
}

// ── CreateUser ────────────────────────────────────────────────────────────────

func TestUserService_CreateUser_Success(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	resp, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
		UserType:  "user",
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "jane@example.com", resp.User.Email)
	assert.Equal(t, "active", resp.User.Status)
	assert.NotEmpty(t, resp.VerificationToken)
}

func TestUserService_CreateUser_DefaultTimezone(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	resp, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
		UserType:  "user",
		// Timezone omitted
	})

	require.NoError(t, err)
	assert.Equal(t, "UTC", resp.User.Timezone)
}

func TestUserService_CreateUser_EmailConflict(t *testing.T) {
	svc := newUserService(&fakeUserRepo{createErr: repository.ErrEmailAlreadyExists}, &fakeUserTokenRepo{})

	_, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
		UserType:  "user",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrEmailAlreadyExists)
}

func TestUserService_CreateUser_TokenFailureIsNonFatal(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{createErr: assert.AnError})

	resp, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
		UserType:  "user",
	})

	// User creation succeeds even when token generation fails.
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Empty(t, resp.VerificationToken)
}

// ── GetUser ───────────────────────────────────────────────────────────────────

func TestUserService_GetUser_Success(t *testing.T) {
	u := sampleUser()
	svc := newUserService(&fakeUserRepo{user: u}, &fakeUserTokenRepo{})

	resp, err := svc.GetUser(context.Background(), u.ID.String())

	require.NoError(t, err)
	assert.Equal(t, u.Email, resp.Email)
}

func TestUserService_GetUser_NotFound(t *testing.T) {
	svc := newUserService(&fakeUserRepo{getByIDErr: repository.ErrUserNotFound}, &fakeUserTokenRepo{})

	_, err := svc.GetUser(context.Background(), uuid.New().String())

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserService_GetUser_InvalidUUID(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	_, err := svc.GetUser(context.Background(), "not-a-uuid")

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

// ── GetUsers ─────────────────────────────────────────────────────────────────

func TestUserService_GetUsers_Success(t *testing.T) {
	users := []models.User{*sampleUser(), *sampleUser()}
	svc := newUserService(&fakeUserRepo{users: users, total: 2}, &fakeUserTokenRepo{})

	limit := 10
	offset := 0
	resp, err := svc.GetUsers(context.Background(), params.PaginationConditions{Limit: &limit, Offset: &offset})

	require.NoError(t, err)
	assert.Len(t, resp.Users, 2)
	assert.Equal(t, int64(2), resp.Total)
	assert.Equal(t, 10, resp.Limit)
	assert.Equal(t, 0, resp.Offset)
}

func TestUserService_GetUsers_DefaultPagination(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	resp, err := svc.GetUsers(context.Background(), params.PaginationConditions{})

	require.NoError(t, err)
	assert.Equal(t, 20, resp.Limit)
	assert.Equal(t, 0, resp.Offset)
}

func TestUserService_GetUsers_LimitCapped(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	over := 500
	resp, err := svc.GetUsers(context.Background(), params.PaginationConditions{Limit: &over})

	require.NoError(t, err)
	assert.Equal(t, 20, resp.Limit)
}

// ── UpdateUser ────────────────────────────────────────────────────────────────

func TestUserService_UpdateUser_Success(t *testing.T) {
	u := sampleUser()
	svc := newUserService(&fakeUserRepo{user: u}, &fakeUserTokenRepo{})

	resp, err := svc.UpdateUser(context.Background(), u.ID.String(), &params.UpdateUserRequest{
		FirstName: "Updated",
	})

	require.NoError(t, err)
	assert.Equal(t, "Updated", resp.FirstName)
}

func TestUserService_UpdateUser_NotFound(t *testing.T) {
	svc := newUserService(&fakeUserRepo{getByIDErr: repository.ErrUserNotFound}, &fakeUserTokenRepo{})

	_, err := svc.UpdateUser(context.Background(), uuid.New().String(), &params.UpdateUserRequest{})

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserService_UpdateUser_InvalidUUID(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	_, err := svc.UpdateUser(context.Background(), "bad-uuid", &params.UpdateUserRequest{})

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

// ── DeleteUser ────────────────────────────────────────────────────────────────

func TestUserService_DeleteUser_Success(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	err := svc.DeleteUser(context.Background(), uuid.New().String())

	require.NoError(t, err)
}

func TestUserService_DeleteUser_NotFound(t *testing.T) {
	svc := newUserService(&fakeUserRepo{deleteErr: repository.ErrUserNotFound}, &fakeUserTokenRepo{})

	err := svc.DeleteUser(context.Background(), uuid.New().String())

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserService_DeleteUser_InvalidUUID(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	err := svc.DeleteUser(context.Background(), "bad-uuid")

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrUserNotFound)
}
