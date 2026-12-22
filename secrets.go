package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
)

func generateSecret(size int) (string, error) {
	if size <= 0 {
		return "", errors.New("secret size must be greater than zero")
	}

	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	return hex.EncodeToString(buf), nil
}
