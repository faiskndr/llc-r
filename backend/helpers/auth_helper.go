package helpers

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// ExtractBearerToken extracts the JWT token from the Authorization header
// It expects the header to be in the format: Authorization: Bearer <token>
// It returns the token string or an error if the format is invalid
func ExtractBearerToken(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is required")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("invalid authorization header format: expected 'Bearer <token>'")
	}

	return parts[1], nil
}

func HashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// DecodeBase64Payload decodes a base64 encoded string into a byte slice
func DecodeBase64Payload(payload string) ([]byte, error) {
	// Add padding if missing
	missingPadding := len(payload) % 4
	if missingPadding != 0 {
		padding := strings.Repeat("=", 4-missingPadding)
		payload += padding
	}

	// Decode base64
	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 payload: %w", err)
	}

	return decoded, nil
}
