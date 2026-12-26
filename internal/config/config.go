package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

type ProjectConfig struct {
	Name        string
	Language    string
	Framework   string
	Port        int
	Docker      bool
	NixOS       bool
	Addons      []string
	Python      PythonConfig
	Django      DjangoConfig
	Redis       RedisConfig
	Postgres    PostgresConfig
	Mongo       MongoConfig
	Mode        ProjectMode
	Environment EnvironmentConfig
}

type ProjectMode string

const (
	ModeBackend   ProjectMode = "backend"
	ModeFrontend  ProjectMode = "frontend"
	ModeFullstack ProjectMode = "fullstack"
)

func (mode ProjectMode) Validate() error {
	switch mode {
	case ModeBackend, ModeFrontend, ModeFullstack:
		return nil
	default:
		return fmt.Errorf("invalid project mode: %q", mode)
	}
}

func (cfg *ProjectConfig) Validate() error {
	if err := cfg.Mode.Validate(); err != nil {
		return fmt.Errorf("invalid project mode: %w", err)
	}
	if cfg.Name == "" {
		return errors.New("project name is required")
	}
	matched, err := regexp.MatchString(
		`^[a-zA-Z0-9_-]+$`,
		cfg.Name,
	)
	if err != nil {
		return fmt.Errorf("failed to validate project name: %w", err)
	}
	if !matched {
		return fmt.Errorf("invalid project name: %s", cfg.Name)
	}
	if cfg.Language == "" {
		return errors.New("language is required")
	}
	if cfg.Framework == "" {
		return errors.New("framework is required")
	}
	if _, ok := supportedFrameworks[cfg.Language]; !ok {
		return fmt.Errorf("unsupported language: %s", cfg.Language)
	}
	if !IsFrameworkSupported(cfg.Language, cfg.Framework) {
		return fmt.Errorf("framework %s is not supported for %s", cfg.Framework, cfg.Language)
	}
	if err := ValidatePort(cfg.Port); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, addon := range cfg.Addons {
		if addon == "" {
			return errors.New("addon name cannot be empty")
		}
		if !slices.Contains(supportedAddons, addon) {
			return fmt.Errorf("unsupported addon: %s", addon)
		}
		if seen[addon] {
			return fmt.Errorf("duplicate addon: %s", addon)
		}
		seen[addon] = true
	}

	// Addons
	if cfg.HasAddon("redis") {
		if err := cfg.Redis.Validate(); err != nil {
			return fmt.Errorf("invalid redis config: %w", err)
		}
	}

	if cfg.HasAddon("postgres") {
		if err := cfg.Postgres.Validate(); err != nil {
			return fmt.Errorf("invalid postgres config: %w", err)
		}
	}

	if cfg.HasAddon("mongodb") {
		if err := cfg.Mongo.Validate(); err != nil {
			return fmt.Errorf("invalid mongo config: %w", err)
		}
	}
	if err := cfg.Environment.Validate(); err != nil {
		return fmt.Errorf("invalid environment config: %w", err)
	}

	// Languages and frameworks
	if cfg.Language == "python" {
		if err := cfg.Python.Validate(); err != nil {
			return err
		}
		if cfg.Framework == "django" {
			if err := cfg.Django.Validate(); err != nil {
				return err
			}
		}
	}
	if err := ValidatePortConflicts(*cfg); err != nil {
		return fmt.Errorf("failed to validate port conflicts: %w", err)
	}
	return nil
}

func (cfg *ProjectConfig) AddAddon(name string) error {
	if !slices.Contains(supportedAddons, name) {
		return fmt.Errorf("unsupported addon: %s", name)
	}
	if cfg.HasAddon(name) {
		return nil
	}
	cfg.Addons = append(cfg.Addons, name)
	return nil
}

func (cfg *ProjectConfig) HasAddon(name string) bool {
	return slices.Contains(cfg.Addons, name)
}

func (cfg *ProjectConfig) GetPath() string {
	return "./" + cfg.Name
}
