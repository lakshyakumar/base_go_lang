package middlewares_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/base_go_lang/backend/internal/api/middlewares"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// nopHandler captures the request body that reached it after middleware ran.
type nopHandler struct {
	body map[string]interface{}
}

func (h *nopHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = json.NewDecoder(r.Body).Decode(&h.body)
	w.WriteHeader(http.StatusOK)
}

func postJSON(t *testing.T, handler http.Handler, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// ── LowercaseMiddleware ───────────────────────────────────────────────────────

func TestLowercaseMiddleware_LowercasesSpecifiedFields(t *testing.T) {
	inner := &nopHandler{}
	h := middlewares.LowercaseMiddleware(map[string]bool{"email": true, "currency": true})(inner)

	postJSON(t, h, map[string]interface{}{
		"email":    "User@Example.COM",
		"currency": "USDC",
		"name":     "Alice", // not in the list — must remain unchanged
	})

	assert.Equal(t, "user@example.com", inner.body["email"])
	assert.Equal(t, "usdc", inner.body["currency"])
	assert.Equal(t, "Alice", inner.body["name"])
}

func TestLowercaseMiddleware_IgnoresFieldsNotInList(t *testing.T) {
	inner := &nopHandler{}
	h := middlewares.LowercaseMiddleware(map[string]bool{"email": true})(inner)

	postJSON(t, h, map[string]interface{}{
		"status": "ACTIVE",
	})

	assert.Equal(t, "ACTIVE", inner.body["status"])
}

func TestLowercaseMiddleware_EmptyBodyPassesThrough(t *testing.T) {
	inner := &nopHandler{}
	h := middlewares.LowercaseMiddleware(map[string]bool{"email": true})(inner)

	req := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestLowercaseMiddleware_InvalidJSONReturns400(t *testing.T) {
	inner := &nopHandler{}
	h := middlewares.LowercaseMiddleware(map[string]bool{"email": true})(inner)

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("not-json"))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var body struct {
		Success bool `json:"success"`
		Error   struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	assert.False(t, body.Success)
	assert.Equal(t, "INVALID_JSON", body.Error.Code)
}

func TestLowercaseMiddleware_NonStringFieldLeftUnchanged(t *testing.T) {
	inner := &nopHandler{}
	// amount is in the list but its value is a number — must not be touched.
	h := middlewares.LowercaseMiddleware(map[string]bool{"amount": true})(inner)

	postJSON(t, h, map[string]interface{}{
		"amount": 1000,
	})

	assert.Equal(t, float64(1000), inner.body["amount"])
}

func TestLowercaseMiddleware_DownstreamBodyIsReadable(t *testing.T) {
	// Verifies the body is still fully readable after the middleware rewrites it.
	inner := &nopHandler{}
	h := middlewares.LowercaseMiddleware(map[string]bool{"email": true})(inner)

	postJSON(t, h, map[string]interface{}{
		"email": "TEST@EXAMPLE.COM",
		"extra": "keep",
	})

	assert.Equal(t, "test@example.com", inner.body["email"])
	assert.Equal(t, "keep", inner.body["extra"])
}
