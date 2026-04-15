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
	"golang.org/x/crypto/bcrypt"
)

// ── fakes ─────────────────────────────────────────────────────────────────────

type fakeUserRepo struct {
	user        *models.User
	users       []models.User
	total       int64
	count       int64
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
func (f *fakeUserRepo) UpdatePasswordHash(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (f *fakeUserRepo) VerifyUserEmail(_ context.Context, _ uuid.UUID) error { return nil }
func (f *fakeUserRepo) CountUsers(_ context.Context) (int64, error)          { return f.count, nil }

type fakeUserTokenRepo struct {
	createErr error
	token     *models.UserToken
	getErr    error
}

func (f *fakeUserTokenRepo) CreateUserToken(_ context.Context, _ *models.UserToken) error {
	return f.createErr
}
func (f *fakeUserTokenRepo) GetUserTokenByHash(_ context.Context, _ string) (*models.UserToken, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.token != nil {
		return f.token, nil
	}
	return nil, repository.ErrUserTokenNotFound
}
func (f *fakeUserTokenRepo) MarkUserTokenUsed(_ context.Context, _ uuid.UUID) error { return nil }
func (f *fakeUserTokenRepo) DeleteExpiredUserTokens(_ context.Context) error        { return nil }

// ── fakeRoleReader ───────────────────────────────────────────────────────────

// fakeRoleReader satisfies the unexported roleReader interface via structural
// typing. Covers both call sites: CreateUser (AssignDefaultRole) and
// GetUser/GetUsers/UpdateUser (GetRoleSlugsForUser).
type fakeRoleReader struct {
	err   error    // returned from AssignDefaultRole
	slugs []string // returned from GetRoleSlugsForUser
}

func (f *fakeRoleReader) AssignDefaultRole(_ context.Context, _ uuid.UUID) error {
	return f.err
}

func (f *fakeRoleReader) GetRoleSlugsForUser(_ context.Context, _ uuid.UUID) ([]string, error) {
	return f.slugs, nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func newUserService(ur *fakeUserRepo, tr *fakeUserTokenRepo) service.UserService {
	return service.NewUserService(ur, tr, &fakeEmailService{}, &fakeRoleReader{})
}

func newUserServiceWithRoleAssigner(ur *fakeUserRepo, tr *fakeUserTokenRepo, ra *fakeRoleReader) service.UserService {
	return service.NewUserService(ur, tr, &fakeEmailService{}, ra)
}

func sampleUser() *models.User {
	u := &models.User{
		BaseModel: models.NewBaseModel(),
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Status:    "active",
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
	})

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "jane@example.com", resp.User.Email)
	assert.Equal(t, "active", resp.User.Status)
}

func TestUserService_CreateUser_EmailConflict(t *testing.T) {
	svc := newUserService(&fakeUserRepo{createErr: repository.ErrEmailAlreadyExists}, &fakeUserTokenRepo{})

	_, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, repository.ErrEmailAlreadyExists)
}

func TestUserService_CreateUser_TokenFailureRollsBack(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{createErr: assert.AnError})

	resp, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
	})

	require.Error(t, err)
	assert.Nil(t, resp)
}

func TestUserService_CreateUser_RoleAssignmentFailureRollsBack(t *testing.T) {
	svc := service.NewUserService(&fakeUserRepo{}, &fakeUserTokenRepo{}, &fakeEmailService{}, &fakeRoleReader{err: assert.AnError})

	resp, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
	})

	require.Error(t, err)
	assert.Nil(t, resp)
}

func TestUserService_CreateUser_EmailFailureRollsBack(t *testing.T) {
	svc := service.NewUserService(&fakeUserRepo{}, &fakeUserTokenRepo{}, &fakeEmailService{sendErr: assert.AnError}, &fakeRoleReader{})

	resp, err := svc.CreateUser(context.Background(), &params.CreateUserRequest{
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Password:  "Secret1!",
	})

	require.Error(t, err)
	assert.Nil(t, resp)
}

// ── GetUser ───────────────────────────────────────────────────────────────────

func TestUserService_GetUser_Success(t *testing.T) {
	u := sampleUser()
	svc := newUserService(&fakeUserRepo{user: u}, &fakeUserTokenRepo{})

	resp, err := svc.GetUser(context.Background(), u.ID.String())

	require.NoError(t, err)
	assert.Equal(t, u.Email, resp.Email)
	// Roles default to an empty slice (not nil) so JSON is always an array.
	assert.NotNil(t, resp.Roles)
}

func TestUserService_GetUser_HydratesRoles(t *testing.T) {
	u := sampleUser()
	svc := newUserServiceWithRoleAssigner(
		&fakeUserRepo{user: u},
		&fakeUserTokenRepo{},
		&fakeRoleReader{slugs: []string{"superadmin", "merchant"}},
	)

	resp, err := svc.GetUser(context.Background(), u.ID.String())

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"superadmin", "merchant"}, resp.Roles)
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

// ── Auth-flow operations ─────────────────────────────────────────────────────

func userWithPassword(t *testing.T, raw string) *models.User {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(raw), 4)
	require.NoError(t, err)
	u := sampleUser()
	u.PasswordHash = string(h)
	return u
}

func TestUserService_GetUserByEmail_Success(t *testing.T) {
	u := sampleUser()
	svc := newUserService(&fakeUserRepo{getByEmail: u}, &fakeUserTokenRepo{})

	resp, err := svc.GetUserByEmail(context.Background(), u.Email)

	require.NoError(t, err)
	assert.Equal(t, u.Email, resp.Email)
}

func TestUserService_GetUserByEmail_NotFound(t *testing.T) {
	svc := newUserService(&fakeUserRepo{getEmailErr: repository.ErrUserNotFound}, &fakeUserTokenRepo{})

	_, err := svc.GetUserByEmail(context.Background(), "ghost@example.com")

	require.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserService_ValidateCredentials_Success(t *testing.T) {
	u := userWithPassword(t, "Secret1!")
	svc := newUserService(&fakeUserRepo{getByEmail: u}, &fakeUserTokenRepo{})

	uid, err := svc.ValidateCredentials(context.Background(), u.Email, "Secret1!")

	require.NoError(t, err)
	assert.Equal(t, u.ID, uid)
}

func TestUserService_ValidateCredentials_WrongPassword(t *testing.T) {
	u := userWithPassword(t, "Secret1!")
	svc := newUserService(&fakeUserRepo{getByEmail: u}, &fakeUserTokenRepo{})

	_, err := svc.ValidateCredentials(context.Background(), u.Email, "Wrong!")

	require.ErrorIs(t, err, service.ErrInvalidPassword)
}

func TestUserService_ValidateCredentials_UserNotFound(t *testing.T) {
	svc := newUserService(&fakeUserRepo{getEmailErr: repository.ErrUserNotFound}, &fakeUserTokenRepo{})

	_, err := svc.ValidateCredentials(context.Background(), "ghost@e.com", "any")

	require.ErrorIs(t, err, service.ErrInvalidPassword)
}

func TestUserService_ValidateCredentials_Inactive(t *testing.T) {
	u := userWithPassword(t, "Secret1!")
	u.Status = "inactive"
	svc := newUserService(&fakeUserRepo{getByEmail: u}, &fakeUserTokenRepo{})

	_, err := svc.ValidateCredentials(context.Background(), u.Email, "Secret1!")

	require.ErrorIs(t, err, service.ErrUserDeactivated)
}

func TestUserService_ValidateCredentials_Locked(t *testing.T) {
	u := userWithPassword(t, "Secret1!")
	future := time.Now().Add(time.Hour)
	u.LockedUntil = &future
	svc := newUserService(&fakeUserRepo{getByEmail: u}, &fakeUserTokenRepo{})

	_, err := svc.ValidateCredentials(context.Background(), u.Email, "Secret1!")

	require.ErrorIs(t, err, service.ErrUserTempLocked)
}

func TestUserService_VerifyPassword_Success(t *testing.T) {
	u := userWithPassword(t, "Secret1!")
	svc := newUserService(&fakeUserRepo{user: u}, &fakeUserTokenRepo{})

	err := svc.VerifyPassword(context.Background(), u.ID, "Secret1!")

	require.NoError(t, err)
}

func TestUserService_VerifyPassword_Wrong(t *testing.T) {
	u := userWithPassword(t, "Secret1!")
	svc := newUserService(&fakeUserRepo{user: u}, &fakeUserTokenRepo{})

	err := svc.VerifyPassword(context.Background(), u.ID, "Wrong!")

	require.ErrorIs(t, err, service.ErrInvalidPassword)
}

func TestUserService_VerifyPassword_UserNotFound(t *testing.T) {
	svc := newUserService(&fakeUserRepo{getByIDErr: repository.ErrUserNotFound}, &fakeUserTokenRepo{})

	err := svc.VerifyPassword(context.Background(), uuid.New(), "x")

	require.ErrorIs(t, err, repository.ErrUserNotFound)
}

func TestUserService_UpdatePassword_Success(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	err := svc.UpdatePassword(context.Background(), uuid.New(), "NewSecret1!")

	require.NoError(t, err)
}

func TestUserService_MarkEmailVerified_Success(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	err := svc.MarkEmailVerified(context.Background(), uuid.New())

	require.NoError(t, err)
}

func TestUserService_RecordSuccessfulLogin_Success(t *testing.T) {
	svc := newUserService(&fakeUserRepo{}, &fakeUserTokenRepo{})

	err := svc.RecordSuccessfulLogin(context.Background(), uuid.New())

	require.NoError(t, err)
}
