package config

import (
	"errors"
	"fmt"
	"regexp"
)

type PythonConfig struct {
	VenvName string
}

var venvNamePattern = regexp.MustCompile(`^\.?[a-zA-Z0-9_-]+$`)

func (cfg PythonConfig) Validate() error {
	if cfg.VenvName == "" {
		return errors.New("venv name is required")
	}

	if !venvNamePattern.MatchString(cfg.VenvName) {
		return fmt.Errorf("invalid venv name %q", cfg.VenvName)
	}

	return nil
}
