package validators_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/base_go_lang/backend/internal/api/validators"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	validators.SetupValidators()
}

// ── currency_code ─────────────────────────────────────────────────────────────

func TestValidateCurrencyCode_Valid(t *testing.T) {
	type req struct {
		Code string `json:"code" validate:"required,currency_code"`
	}
	for _, code := range []string{"USDC", "USDT", "BTC", "ETH", "SOL"} {
		assert.NoError(t, validators.ValidateStruct(&req{Code: code}), code)
	}
}

func TestValidateCurrencyCode_Invalid(t *testing.T) {
	type req struct {
		Code string `json:"code" validate:"required,currency_code"`
	}
	for _, code := range []string{"XRP", "usdc", "DOGE", ""} {
		assert.Error(t, validators.ValidateStruct(&req{Code: code}), code)
	}
}

// ── blockchain_family ─────────────────────────────────────────────────────────

func TestValidateBlockchainFamily_Valid(t *testing.T) {
	type req struct {
		Family string `json:"family" validate:"required,blockchain_family"`
	}
	for _, f := range []string{"ETH_Family", "BTC_Family", "TRX_Family", "SOL_Family"} {
		assert.NoError(t, validators.ValidateStruct(&req{Family: f}), f)
	}
}

func TestValidateBlockchainFamily_Invalid(t *testing.T) {
	type req struct {
		Family string `json:"family" validate:"required,blockchain_family"`
	}
	assert.Error(t, validators.ValidateStruct(&req{Family: "eth_family"}))
	assert.Error(t, validators.ValidateStruct(&req{Family: "unknown"}))
}

// ── blockchain_network ────────────────────────────────────────────────────────

func TestValidateBlockchainNetwork_Valid(t *testing.T) {
	type req struct {
		Network string `json:"network" validate:"required,blockchain_network"`
	}
	for _, n := range []string{"ethereum", "bitcoin", "tron", "solana"} {
		assert.NoError(t, validators.ValidateStruct(&req{Network: n}), n)
	}
}

func TestValidateBlockchainNetwork_Invalid(t *testing.T) {
	type req struct {
		Network string `json:"network" validate:"required,blockchain_network"`
	}
	assert.Error(t, validators.ValidateStruct(&req{Network: "Ethereum"}))
	assert.Error(t, validators.ValidateStruct(&req{Network: "polygon"}))
}

// ── tx_hash ───────────────────────────────────────────────────────────────────

func TestValidateTxHash_Valid(t *testing.T) {
	type req struct {
		Hash string `json:"hash" validate:"required,tx_hash"`
	}
	// Ethereum-style (0x prefix)
	assert.NoError(t, validators.ValidateStruct(&req{
		Hash: "0xabc123def456abc123def456abc123def456abc123def456abc123def456abc1",
	}))
	// Bitcoin-style (no prefix, 64 hex chars)
	assert.NoError(t, validators.ValidateStruct(&req{
		Hash: "abc123def456abc123def456abc123def456abc123def456abc123def456abc1",
	}))
}

func TestValidateTxHash_Invalid(t *testing.T) {
	type req struct {
		Hash string `json:"hash" validate:"required,tx_hash"`
	}
	assert.Error(t, validators.ValidateStruct(&req{Hash: "tooshort"}))
	assert.Error(t, validators.ValidateStruct(&req{Hash: "0xGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG"}))
}

// ── order_direction ───────────────────────────────────────────────────────────

func TestValidateOrderDirection_Valid(t *testing.T) {
	type req struct {
		Dir string `json:"dir" validate:"required,order_direction"`
	}
	for _, d := range []string{"ASC", "DESC", "asc", "desc"} {
		assert.NoError(t, validators.ValidateStruct(&req{Dir: d}), d)
	}
}

func TestValidateOrderDirection_Invalid(t *testing.T) {
	type req struct {
		Dir string `json:"dir" validate:"required,order_direction"`
	}
	assert.Error(t, validators.ValidateStruct(&req{Dir: "ASCENDING"}))
}

// ── password_complexity ───────────────────────────────────────────────────────

func TestPasswordComplexity_Valid(t *testing.T) {
	type req struct {
		Password string `json:"password" validate:"required,password_complexity"`
	}
	assert.NoError(t, validators.ValidateStruct(&req{Password: "Secret1!"}))
	assert.NoError(t, validators.ValidateStruct(&req{Password: "Str0ng@Pass"}))
}

func TestPasswordComplexity_Invalid(t *testing.T) {
	type req struct {
		Password string `json:"password" validate:"required,password_complexity"`
	}
	assert.Error(t, validators.ValidateStruct(&req{Password: "short1!"}))        // too short
	assert.Error(t, validators.ValidateStruct(&req{Password: "alllowercase1!"})) // no upper
	assert.Error(t, validators.ValidateStruct(&req{Password: "ALLUPPERCASE1!"})) // no lower
	assert.Error(t, validators.ValidateStruct(&req{Password: "NoDigitsHere!"}))  // no digit
	assert.Error(t, validators.ValidateStruct(&req{Password: "NoSpecial1Char"})) // no special
}

// ── identifier_format ─────────────────────────────────────────────────────────

func TestIdentifierFormat_Valid(t *testing.T) {
	type req struct {
		Name string `json:"name" validate:"required,identifier_format"`
	}
	for _, n := range []string{"user_name", "MyService", "api2", "a1"} {
		assert.NoError(t, validators.ValidateStruct(&req{Name: n}), n)
	}
}

func TestIdentifierFormat_Invalid(t *testing.T) {
	type req struct {
		Name string `json:"name" validate:"required,identifier_format"`
	}
	assert.Error(t, validators.ValidateStruct(&req{Name: "1starts_with_digit"}))
	assert.Error(t, validators.ValidateStruct(&req{Name: "ends_with_"}))
	assert.Error(t, validators.ValidateStruct(&req{Name: "has-hyphen"}))
	assert.Error(t, validators.ValidateStruct(&req{Name: "a"})) // single char — no end char
}

// ── BindAndValidate ───────────────────────────────────────────────────────────

type depositRequest struct {
	Currency string `json:"currency" validate:"required,currency_code"`
	Network  string `json:"network"  validate:"required,blockchain_network"`
}

func bindRequest(t *testing.T, body interface{}) error {
	t.Helper()
	b, err := json.Marshal(body)
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(b))
	var req depositRequest
	return validators.BindAndValidate(r, &req)
}

func TestBindAndValidate_ValidBody(t *testing.T) {
	err := bindRequest(t, map[string]string{"currency": "USDC", "network": "ethereum"})
	assert.NoError(t, err)
}

func TestBindAndValidate_InvalidJSON(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString("not-json"))
	var req depositRequest
	err := validators.BindAndValidate(r, &req)
	assert.ErrorIs(t, err, validators.ErrInvalidJSON)
}

func TestBindAndValidate_ValidationErrors_ContainsFieldDetails(t *testing.T) {
	err := bindRequest(t, map[string]string{"currency": "XRP", "network": "polygon"})
	require.Error(t, err)

	var ve validators.ValidationErrors
	require.True(t, errors.As(err, &ve), "expected ValidationErrors")
	assert.Len(t, ve, 2)

	fields := map[string]bool{}
	for _, fe := range ve {
		fields[fe.Field] = true
		assert.NotEmpty(t, fe.Message)
		assert.NotEmpty(t, fe.Tag)
	}
	assert.True(t, fields["currency"], "currency field should be reported")
	assert.True(t, fields["network"], "network field should be reported")
}

func TestBindAndValidate_MissingRequiredField(t *testing.T) {
	err := bindRequest(t, map[string]string{"currency": "USDC"}) // network missing
	require.Error(t, err)

	var ve validators.ValidationErrors
	require.True(t, errors.As(err, &ve))

	require.Len(t, ve, 1)
	assert.Equal(t, "network", ve[0].Field)
	assert.Equal(t, "required", ve[0].Tag)
}

func TestBindAndValidate_JSONFieldNamesUsedInErrors(t *testing.T) {
	// Verifies that validation errors use the json tag name ("currency")
	// not the Go struct field name ("Currency").
	err := bindRequest(t, map[string]string{"currency": "INVALID", "network": "ethereum"})
	require.Error(t, err)

	var ve validators.ValidationErrors
	require.True(t, errors.As(err, &ve))
	assert.Equal(t, "currency", ve[0].Field)
}
