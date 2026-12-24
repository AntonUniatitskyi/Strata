package secrets

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strata/internal/config"
)

type Project struct {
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

func Generate(cfg config.ProjectConfig) (Project, error) {
	secrets := Project{}
	secretKey, err := generateSecret(32)
	if err != nil {
		return Project{}, fmt.Errorf("failed to generate secret key: %w", err)
	}
	secrets.SecretKey = secretKey
	if cfg.HasAddon("postgres") {
		postgresPassword, err := generateSecret(24)
		secrets.PostgresPassword = postgresPassword
		if err != nil {
			return Project{}, fmt.Errorf("failed to generate postgres password: %w", err)
		}
	}
	if cfg.HasAddon("mongodb") {
		mongodbPassword, err := generateSecret(24)
		secrets.MongoPassword = mongodbPassword
		if err != nil {
			return Project{}, fmt.Errorf("failed to generate mongodb password: %w", err)
		}
	}
	return secrets, nil
}
