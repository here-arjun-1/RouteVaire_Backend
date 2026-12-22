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

func GenerateEndpointID() (string, error) {
	return GeneratePrefixedID("ep_", 12)
}

func GenerateEndpointSecret() (string, error) {
	return GeneratePrefixedID("whsec_", 32)
}

func GenerateEventID() (string, error) {
	return GeneratePrefixedID("evt_", 12)
}

func GenerateSubscriptionID() (string, error) {
	return GeneratePrefixedID("sub_", 12)
}

func GenerateDLQID() (string, error) {
	return GeneratePrefixedID("dlq_", 12)
}
