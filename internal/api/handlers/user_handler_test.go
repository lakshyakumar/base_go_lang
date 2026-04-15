package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/handlers"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/base_go_lang/backend/internal/repository"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	validators.SetupValidators()
}

// ── fake ──────────────────────────────────────────────────────────────────────

type fakeUserService struct {
	createResp *params.CreateUserResponse
	createErr  error
	getResp    *params.UserResponse
	getErr     error
	listResp   *params.GetUsersResponse
	listErr    error
	updateResp *params.UserResponse
	updateErr  error
	deleteErr  error
}

func (f *fakeUserService) CreateUser(_ context.Context, _ *params.CreateUserRequest) (*params.CreateUserResponse, error) {
	return f.createResp, f.createErr
}
func (f *fakeUserService) GetUser(_ context.Context, _ string) (*params.UserResponse, error) {
	return f.getResp, f.getErr
}
func (f *fakeUserService) GetUserByEmail(_ context.Context, _ string) (*params.UserResponse, error) {
	return f.getResp, f.getErr
}
func (f *fakeUserService) GetUsers(_ context.Context, _ params.PaginationConditions) (*params.GetUsersResponse, error) {
	return f.listResp, f.listErr
}
func (f *fakeUserService) UpdateUser(_ context.Context, _ string, _ *params.UpdateUserRequest) (*params.UserResponse, error) {
	return f.updateResp, f.updateErr
}
func (f *fakeUserService) DeleteUser(_ context.Context, _ string) error {
	return f.deleteErr
}
func (f *fakeUserService) ValidateCredentials(_ context.Context, _, _ string) (uuid.UUID, error) {
	return uuid.Nil, nil
}
func (f *fakeUserService) VerifyPassword(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (f *fakeUserService) UpdatePassword(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (f *fakeUserService) MarkEmailVerified(_ context.Context, _ uuid.UUID) error {
	return nil
}
func (f *fakeUserService) RecordSuccessfulLogin(_ context.Context, _ uuid.UUID) error {
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

func newUserHandler(svc *fakeUserService) *handlers.UserHandler {
	return handlers.NewUserHandler(svc)
}

func jsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return bytes.NewBuffer(b)
}

func requestWithID(method, id string, body *bytes.Buffer) *http.Request {
	var r *http.Request
	if body != nil {
		r = httptest.NewRequest(method, "/users/"+id, body)
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, "/users/"+id, nil)
	}
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

func sampleUserResp() *params.UserResponse {
	return &params.UserResponse{
		ID:        "00000000-0000-0000-0000-000000000001",
		FirstName: "Jane",
		LastName:  "Doe",
		Email:     "jane@example.com",
		Status:    "active",
		Role:      "user",
		UserType:  "user",
		Timezone:  "UTC",
	}
}

// userEnvelope is used to decode the standard API response in user handler tests.
type userEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// ── POST /users ───────────────────────────────────────────────────────────────

func TestUserHandler_CreateUser_201(t *testing.T) {
	svc := &fakeUserService{
		createResp: &params.CreateUserResponse{User: *sampleUserResp(), VerificationToken: "tok"},
	}
	h := newUserHandler(svc)

	body := jsonBody(t, map[string]string{
		"firstName": "Jane",
		"lastName":  "Doe",
		"email":     "jane@example.com",
		"password":  "Secret1!",
		"userType":  "user",
	})
	r := httptest.NewRequest(http.MethodPost, "/users", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateUser(w, r)

	require.Equal(t, http.StatusCreated, w.Code)
	var e userEnvelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestUserHandler_CreateUser_ValidationError(t *testing.T) {
	h := newUserHandler(&fakeUserService{})

	body := jsonBody(t, map[string]string{"email": "not-valid"})
	r := httptest.NewRequest(http.MethodPost, "/users", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateUser(w, r)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUserHandler_CreateUser_EmailConflict_409(t *testing.T) {
	svc := &fakeUserService{createErr: repository.ErrEmailAlreadyExists}
	h := newUserHandler(svc)

	body := jsonBody(t, map[string]string{
		"firstName": "Jane",
		"lastName":  "Doe",
		"email":     "jane@example.com",
		"password":  "Secret1!",
		"userType":  "user",
	})
	r := httptest.NewRequest(http.MethodPost, "/users", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.CreateUser(w, r)

	require.Equal(t, http.StatusConflict, w.Code)
}

// ── GET /users/{id} ───────────────────────────────────────────────────────────

func TestUserHandler_GetUser_200(t *testing.T) {
	svc := &fakeUserService{getResp: sampleUserResp()}
	h := newUserHandler(svc)

	r := requestWithID(http.MethodGet, "some-id", nil)
	w := httptest.NewRecorder()

	h.GetUser(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var e userEnvelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestUserHandler_GetUser_404(t *testing.T) {
	svc := &fakeUserService{getErr: repository.ErrUserNotFound}
	h := newUserHandler(svc)

	r := requestWithID(http.MethodGet, "missing-id", nil)
	w := httptest.NewRecorder()

	h.GetUser(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

// ── GET /users ────────────────────────────────────────────────────────────────

func TestUserHandler_GetUsers_200(t *testing.T) {
	svc := &fakeUserService{
		listResp: &params.GetUsersResponse{
			Users: []params.UserResponse{*sampleUserResp()},
			Total: 1, Limit: 20, Offset: 0,
		},
	}
	h := newUserHandler(svc)

	r := httptest.NewRequest(http.MethodGet, "/users?limit=20&offset=0", nil)
	w := httptest.NewRecorder()

	h.GetUsers(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var e userEnvelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

// ── PUT /users/{id} ───────────────────────────────────────────────────────────

func TestUserHandler_UpdateUser_200(t *testing.T) {
	updated := sampleUserResp()
	updated.FirstName = "Updated"
	svc := &fakeUserService{updateResp: updated}
	h := newUserHandler(svc)

	body := jsonBody(t, map[string]string{"firstName": "Updated"})
	r := requestWithID(http.MethodPut, "some-id", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.UpdateUser(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var e userEnvelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&e))
	assert.True(t, e.Success)
	assert.NotNil(t, e.Data)
}

func TestUserHandler_UpdateUser_404(t *testing.T) {
	svc := &fakeUserService{updateErr: repository.ErrUserNotFound}
	h := newUserHandler(svc)

	body := jsonBody(t, map[string]string{})
	r := requestWithID(http.MethodPut, "missing-id", body)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.UpdateUser(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}

// ── DELETE /users/{id} ────────────────────────────────────────────────────────

func TestUserHandler_DeleteUser_200(t *testing.T) {
	h := newUserHandler(&fakeUserService{})

	r := requestWithID(http.MethodDelete, "some-id", nil)
	w := httptest.NewRecorder()

	h.DeleteUser(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var e userEnvelope
	require.NoError(t, json.NewDecoder(w.Body).Decode(&e))
	assert.True(t, e.Success)
}

func TestUserHandler_DeleteUser_404(t *testing.T) {
	svc := &fakeUserService{deleteErr: repository.ErrUserNotFound}
	h := newUserHandler(svc)

	r := requestWithID(http.MethodDelete, "missing-id", nil)
	w := httptest.NewRecorder()

	h.DeleteUser(w, r)

	require.Equal(t, http.StatusNotFound, w.Code)
}
