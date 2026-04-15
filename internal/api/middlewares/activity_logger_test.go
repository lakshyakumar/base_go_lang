package middlewares_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/base_go_lang/backend/internal/api/params"
	"github.com/base_go_lang/backend/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeActivityLogService satisfies service.ActivityLogService. Only Record is
// exercised by the middleware — the two List methods are stubbed to zero values.
type fakeActivityLogService struct {
	mu        sync.Mutex
	calls     []service.RecordActivityInput
	recordErr error
}

func (f *fakeActivityLogService) Record(_ context.Context, in service.RecordActivityInput) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, in)
	return f.recordErr
}

func (f *fakeActivityLogService) ListByUserID(_ context.Context, _ uuid.UUID, _ params.PaginationConditions) (*params.ListActivityLogsResponse, error) {
	return nil, nil
}

func (f *fakeActivityLogService) ListAll(_ context.Context, _ params.PaginationConditions) (*params.ListActivityLogsResponse, error) {
	return nil, nil
}

func (f *fakeActivityLogService) snapshot() []service.RecordActivityInput {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]service.RecordActivityInput, len(f.calls))
	copy(out, f.calls)
	return out
}

// okHandler writes the given status and a tiny body.
func okHandler(status int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	})
}

// waitForCall polls for the detached Record goroutine — the middleware runs it
// synchronously at the end of ServeHTTP, but uses context.Background(), so we
// just need to wait briefly in case the fake ever moves to async in the future.
func waitForCall(t *testing.T, f *fakeActivityLogService, want int) {
	t.Helper()
	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		if len(f.snapshot()) >= want {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	require.Failf(t, "timeout", "wanted %d Record calls, got %d", want, len(f.snapshot()))
}

// ── skip paths ───────────────────────────────────────────────────────────────

func TestActivityLogger_SkipsGET(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusOK))

	r := httptest.NewRequest(http.MethodGet, "/x", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, uuid.New().String()))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, fake.snapshot(), "GET must not be audited")
}

func TestActivityLogger_SkipsHEAD(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusOK))

	r := httptest.NewRequest(http.MethodHead, "/x", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, uuid.New().String()))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	assert.Empty(t, fake.snapshot(), "HEAD must not be audited")
}

func TestActivityLogger_SkipsOPTIONS(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusOK))

	r := httptest.NewRequest(http.MethodOptions, "/x", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, uuid.New().String()))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	assert.Empty(t, fake.snapshot(), "OPTIONS must not be audited")
}

// ── anonymous requests ───────────────────────────────────────────────────────

func TestActivityLogger_SkipsWhenNoUserID(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusOK))

	// No UserIDKey in context — simulates a public POST (e.g. /auth/signup before
	// AuthMiddleware would run, if composition ever changed).
	r := httptest.NewRequest(http.MethodPost, "/public", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, fake.snapshot(), "unauthenticated requests must not be audited")
}

func TestActivityLogger_SkipsOnInvalidUserID(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusOK))

	r := httptest.NewRequest(http.MethodPost, "/x", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, "not-a-uuid"))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	assert.Empty(t, fake.snapshot(), "malformed user IDs must not be audited")
}

// ── happy path ───────────────────────────────────────────────────────────────

func TestActivityLogger_RecordsPOST(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusCreated))

	uid := uuid.New()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/roles", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, uid.String()))
	r.RemoteAddr = "203.0.113.5:54321"
	r.Header.Set("User-Agent", "curl/8.0")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.Equal(t, http.StatusCreated, w.Code)
	waitForCall(t, fake, 1)
	calls := fake.snapshot()
	require.Len(t, calls, 1)

	got := calls[0]
	assert.Equal(t, uid, got.UserID)
	assert.Equal(t, "POST", got.Method)
	assert.Equal(t, "/api/v1/roles", got.Path)
	assert.Equal(t, http.StatusCreated, got.StatusCode)
	require.NotNil(t, got.IP)
	assert.Equal(t, "203.0.113.5", *got.IP)
	require.NotNil(t, got.UserAgent)
	assert.Equal(t, "curl/8.0", *got.UserAgent)
}

func TestActivityLogger_RecordsDELETEWithNoUserAgent(t *testing.T) {
	fake := &fakeActivityLogService{}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusNoContent))

	uid := uuid.New()
	r := httptest.NewRequest(http.MethodDelete, "/api/v1/users/1", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, uid.String()))
	r.Header.Del("User-Agent")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	waitForCall(t, fake, 1)
	got := fake.snapshot()[0]
	assert.Equal(t, "DELETE", got.Method)
	assert.Nil(t, got.UserAgent, "empty UA must be nil, not empty string")
}

// ── write failure ────────────────────────────────────────────────────────────

func TestActivityLogger_SwallowsRecordErrors(t *testing.T) {
	// A repo error must not propagate to the client — the request response is
	// already written before Record is called, and we don't want audit outages
	// to break writes.
	fake := &fakeActivityLogService{recordErr: errors.New("db down")}
	h := middlewares.ActivityLogger(fake)(okHandler(http.StatusOK))

	r := httptest.NewRequest(http.MethodPost, "/x", nil).
		WithContext(context.WithValue(context.Background(), middlewares.UserIDKey, uuid.New().String()))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	require.Equal(t, http.StatusOK, w.Code, "client still sees 200 despite audit failure")
	assert.Len(t, fake.snapshot(), 1, "Record was still attempted")
}
