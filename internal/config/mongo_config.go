package config

import "fmt"

type MongoConfig struct {
	Version  string
	Port     int
	Database string
	User     string
}

func DefaultMongoConfig() MongoConfig {
	return MongoConfig{
		Version:  "8.0",
		Port:     27017,
		Database: "app",
		User:     "admin",
	}
}

func (cfg MongoConfig) Validate() error {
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
