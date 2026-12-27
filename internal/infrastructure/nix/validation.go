package nix

import (
	"fmt"
	"regexp"
)

var packageNamePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*$`)

func ValidatePackageName(name string) error {
	if name == "" {
		return fmt.Errorf("nix package name cannot be empty")
	}
	if !packageNamePattern.MatchString(name) {
		return fmt.Errorf("invalid nix package name %q", name)
	}
	return nil
}
