// Package token provides helpers for generating and hashing opaque tokens.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// GenerateRandom returns a cryptographically random hex-encoded string of
// the given byte length. For a 32-byte token this produces a 64-char string.
func GenerateRandom(byteLen int) (string, error) {
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// SHA256Hex returns the lowercase hex-encoded SHA-256 digest of the input string.
// Use this to hash raw tokens before storing them in the database.
func SHA256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
