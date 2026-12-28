// Package identity implements credential primitives for the synthetic wallet lab.
package identity

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	iterations = 600000
	saltSize   = 16
	keySize    = 32
	prefix     = "pbkdf2-sha256-v1"
)

var ErrPassword = errors.New("invalid password")

// HashPassword uses the Go standard library KDF and a fresh random salt.
// Passwords are never normalized or silently truncated.
func HashPassword(password string) (string, error) {
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 15 || len(password) > 1024 {
		return "", ErrPassword
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keySize)
	if err != nil {
		return "", err
	}
	return prefix + "$" + hex.EncodeToString(salt) + "$" + hex.EncodeToString(key), nil
}

// VerifyPassword rejects unsupported encodings and never accepts caller-supplied
// work factors. The authentication boundary must rate-limit before calling it.
func VerifyPassword(password, encoded string) bool {
	if len(password) > 1024 || !utf8.ValidString(password) {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 3 || parts[0] != prefix || len(parts[1]) != saltSize*2 || len(parts[2]) != keySize*2 {
		return false
	}
	salt, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keySize)
	return err == nil && subtle.ConstantTimeCompare(key, expected) == 1
}

// NewSession returns an opaque bearer token and its storage digest.
// Only the digest may be persisted; never log either credential.
func NewSession() (token, digest string, err error) {
	var raw [32]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", err
	}
	token = hex.EncodeToString(raw[:])
	digest, err = SessionDigest(token)
	return
}

// SessionDigest validates the canonical token before hashing.
func SessionDigest(token string) (string, error) {
	if len(token) != 64 || strings.ToLower(token) != token {
		return "", errors.New("invalid session")
	}
	if _, err := hex.DecodeString(token); err != nil {
		return "", errors.New("invalid session")
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:]), nil
}
