// Package secrets encrypts third-party credentials (e.g. users' LLM API keys)
// at rest with AES-256-GCM. Unlike the app's own API keys (hashed, never
// recoverable), these must be decrypted to call the provider.
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
)

var ErrNoKey = errors.New("secrets: SECRETS_ENCRYPTION_KEY (or JWT_SECRET) must be set")
var ErrCorrupt = errors.New("secrets: ciphertext is invalid or was encrypted with another key")

// Box encrypts/decrypts strings with a fixed 32-byte key.
type Box struct {
	aead cipher.AEAD
}

// NewBox derives a 256-bit key from passphrase via SHA-256.
func NewBox(passphrase string) (*Box, error) {
	if passphrase == "" {
		return nil, ErrNoKey
	}
	key := sha256.Sum256([]byte(passphrase))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead: aead}, nil
}

// FromEnv uses SECRETS_ENCRYPTION_KEY, falling back to JWT_SECRET so local
// setups work without extra config. Rotating the key makes stored secrets
// unreadable (users must re-enter them).
func FromEnv() (*Box, error) {
	key := os.Getenv("SECRETS_ENCRYPTION_KEY")
	if key == "" {
		key = os.Getenv("JWT_SECRET")
	}
	return NewBox(key)
}

// Encrypt returns base64(nonce || ciphertext).
func (b *Box) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := b.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (b *Box) Decrypt(encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) < b.aead.NonceSize() {
		return "", ErrCorrupt
	}
	nonce, ct := raw[:b.aead.NonceSize()], raw[b.aead.NonceSize():]
	pt, err := b.aead.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", ErrCorrupt
	}
	return string(pt), nil
}

// Hint returns the last 4 characters for display ("…abcd").
func Hint(secret string) string {
	if len(secret) <= 4 {
		return "…"
	}
	return "…" + secret[len(secret)-4:]
}
