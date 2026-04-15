package middlewares_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRateLimiter_AllowsWithinCapacity(t *testing.T) {
	rl := middlewares.NewRateLimiter(10, 5)
	for i := 0; i < 5; i++ {
		assert.True(t, rl.Allow("127.0.0.1"), "request %d should be allowed", i+1)
	}
}

func TestRateLimiter_BlocksOverCapacity(t *testing.T) {
	rl := middlewares.NewRateLimiter(1, 3) // 1/s refill, 3 burst
	// Exhaust the bucket.
	for i := 0; i < 3; i++ {
		rl.Allow("10.0.0.1")
	}
	assert.False(t, rl.Allow("10.0.0.1"), "should be rate limited after burst")
}

func TestRateLimiter_SeparateKeysAreIndependent(t *testing.T) {
	rl := middlewares.NewRateLimiter(1, 1)
	assert.True(t, rl.Allow("a"))
	assert.False(t, rl.Allow("a"))
	assert.True(t, rl.Allow("b")) // different key, fresh bucket
}

func TestRateLimiter_Middleware_Returns429(t *testing.T) {
	rl := middlewares.NewRateLimiter(1, 1)
	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First request passes.
	w1 := httptest.NewRecorder()
	r1 := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	r1.RemoteAddr = "192.168.1.1:12345"
	handler.ServeHTTP(w1, r1)
	require.Equal(t, http.StatusOK, w1.Code)

	// Second request is rate limited.
	w2 := httptest.NewRecorder()
	r2 := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	r2.RemoteAddr = "192.168.1.1:12346"
	handler.ServeHTTP(w2, r2)
	require.Equal(t, http.StatusTooManyRequests, w2.Code)

	var body struct {
		Success bool `json:"success"`
		Error   struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(w2.Body).Decode(&body))
	assert.False(t, body.Success)
	assert.Equal(t, "RATE_LIMITED", body.Error.Code)
	assert.NotEmpty(t, w2.Header().Get("Retry-After"))
}
