package token_test

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/base_go_lang/backend/pkg/utils/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandom_Length(t *testing.T) {
	for _, byteLen := range []int{16, 32, 64} {
		raw, err := token.GenerateRandom(byteLen)
		require.NoError(t, err)
		// hex encoding doubles the byte length
		assert.Len(t, raw, byteLen*2)
	}
}

func TestGenerateRandom_IsHex(t *testing.T) {
	raw, err := token.GenerateRandom(32)
	require.NoError(t, err)
	_, decodeErr := hex.DecodeString(raw)
	assert.NoError(t, decodeErr, "output should be valid hex")
}

func TestGenerateRandom_Unique(t *testing.T) {
	a, err := token.GenerateRandom(32)
	require.NoError(t, err)
	b, err := token.GenerateRandom(32)
	require.NoError(t, err)
	assert.NotEqual(t, a, b, "two calls should produce different tokens")
}

func TestSHA256Hex_Deterministic(t *testing.T) {
	h1 := token.SHA256Hex("hello")
	h2 := token.SHA256Hex("hello")
	assert.Equal(t, h1, h2)
}

func TestSHA256Hex_KnownValue(t *testing.T) {
	// echo -n "hello" | sha256sum
	expected := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	assert.Equal(t, expected, token.SHA256Hex("hello"))
}

func TestSHA256Hex_DifferentInputs(t *testing.T) {
	assert.NotEqual(t, token.SHA256Hex("a"), token.SHA256Hex("b"))
}

func TestSHA256Hex_IsLowerHex(t *testing.T) {
	h := token.SHA256Hex("test")
	assert.Equal(t, strings.ToLower(h), h, "output should be lowercase hex")
	assert.Len(t, h, 64, "SHA-256 hex digest should be 64 chars")
}
