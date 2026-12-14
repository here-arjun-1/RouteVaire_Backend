package security

import (
	"crypto/rand"
	"encoding/hex"
)

func GeneratePrefixedID(prefix string, numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

func GenerateAppID() (string, error) {
	return GeneratePrefixedID("app_", 12)
}
