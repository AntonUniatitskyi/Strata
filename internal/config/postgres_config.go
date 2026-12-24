package config

import (
	"fmt"
)

type PostgresConfig struct {
	Version  string
	Port     int
	Database string
	User     string
}

func DefaultPostgresConfig() PostgresConfig {
	return PostgresConfig{
		Version:  "17-alpine",
		Port:     5432,
		Database: "app",
		User:     "postgres",
	}
}

func (cfg PostgresConfig) Validate() error {
	if err := validateImageTag(cfg.Version); err != nil {
		return err
	}
	if err := ValidatePort(cfg.Port); err != nil {
		return err
	}
	if cfg.Database == "" {
		return fmt.Errorf("database is required")
	}
	if cfg.User == "" {
		return fmt.Errorf("user is required")
	}
	return nil
}
