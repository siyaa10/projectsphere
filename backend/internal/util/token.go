package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

// GenerateSecureToken creates a cryptographically random URL-safe token and its SHA-256 hex hash.
func GenerateSecureToken(numBytes int) (plaintext string, sha256Hash string, err error) {
	if numBytes < 32 {
		numBytes = 32
	}
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("failed to generate random token: %w", err)
	}
	plaintext = base64.RawURLEncoding.EncodeToString(buf)
	sha256Hash = HashToken(plaintext)
	return plaintext, sha256Hash, nil
}

// HashToken computes the SHA-256 hex digest of a plaintext token.
func HashToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}
