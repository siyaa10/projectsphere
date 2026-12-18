package util

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
)

var nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9]+`)

// GenerateOrgCode creates a URL-safe, unique-friendly organization code/slug from a name.
func GenerateOrgCode(name string) string {
	base := strings.ToLower(strings.TrimSpace(name))
	base = nonAlphanumericRegex.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if len(base) > 24 {
		base = strings.TrimRight(base[:24], "-")
	}
	if base == "" {
		base = "org"
	}

	suffixBytes := make([]byte, 3)
	if _, err := rand.Read(suffixBytes); err != nil {
		return base
	}
	return base + "-" + hex.EncodeToString(suffixBytes)
}

// NormalizeSlug normalizes a user-provided code/slug into lowercase hyphenated form.
func NormalizeSlug(slug string) string {
	s := strings.ToLower(strings.TrimSpace(slug))
	s = nonAlphanumericRegex.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
