package util

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

const minPasswordLength = 8

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	if len(password) < minPasswordLength {
		return "", fmt.Errorf("password must be at least %d characters", minPasswordLength)
	}
	if len(password) > 72 {
		return "", errors.New("password must not exceed 72 bytes")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashed), nil
}

// VerifyPassword compares a bcrypt password hash against a plaintext password.
func VerifyPassword(hash, password string) error {
	if hash == "" || password == "" {
		return errors.New("invalid credentials")
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
