package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strata/internal/config"
)

type ProjectSecrets struct {
	SecretKey        string
	PostgresPassword string
	MongoPassword    string
}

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

func generateProjectSecrets(cfg config.ProjectConfig) (ProjectSecrets, error) {
	secrets := ProjectSecrets{}
	secretKey, err := generateSecret(32)
	if err != nil {
		return ProjectSecrets{}, fmt.Errorf("failed to generate secret key: %w", err)
	}
	secrets.SecretKey = secretKey
	if cfg.HasAddon("postgres") {
		postgresPassword, err := generateSecret(24)
		secrets.PostgresPassword = postgresPassword
		if err != nil {
			return ProjectSecrets{}, fmt.Errorf("failed to generate postgres password: %w", err)
		}
	}
	if cfg.HasAddon("mongodb") {
		mongodbPassword, err := generateSecret(24)
		secrets.MongoPassword = mongodbPassword
		if err != nil {
			return ProjectSecrets{}, fmt.Errorf("failed to generate mongodb password: %w", err)
		}
	}
	return secrets, nil
}
