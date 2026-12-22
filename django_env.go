package main

import "fmt"

type DjangoEnvData struct {
	ProjectConfig
	SecretKey  string
	DBPassword string
}

func buildDjangoEnvData(cfg ProjectConfig) (DjangoEnvData, error) {
	data := DjangoEnvData{
		ProjectConfig: cfg,
	}
	secretKey, err := generateSecret(32)
	if err != nil {
		return data, fmt.Errorf("failed to generate secret key: %w", err)
	}
	data.SecretKey = secretKey
	if cfg.HasAddon("postgres") {
		dbPassword, err := generateSecret(24)
		if err != nil {
			return DjangoEnvData{}, fmt.Errorf("failed to generate database password: %w", err)
		}
		data.DBPassword = dbPassword
	}
	return data, nil
}
