package config

import (
	"errors"
	"fmt"
	"regexp"
)

type DjangoConfig struct {
	ModuleName string
	Apps       []string
	FlatLayout bool
	EnableDRF  bool
}

var djangoModulePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func (cfg DjangoConfig) Validate() error {
	if cfg.ModuleName == "" {
		return errors.New("django module name is required")
	}

	if !djangoModulePattern.MatchString(cfg.ModuleName) {
		return fmt.Errorf("invalid django module name %q", cfg.ModuleName)
	}

	seen := make(map[string]bool)
	for _, app := range cfg.Apps {
		if app == "" {
			return errors.New("django app name cannot be empty")
		}
		if !djangoModulePattern.MatchString(app) {
			return fmt.Errorf("invalid django app name %q", app)
		}
		if app == cfg.ModuleName {
			return fmt.Errorf("django app name %q cannot match module name", app)
		}
		if seen[app] {
			return fmt.Errorf("duplicate django app: %s", app)
		}
		seen[app] = true
	}

	return nil
}
