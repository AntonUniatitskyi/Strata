package config

import (
	"fmt"
	"strings"
)

type ToolSource string

const (
	SourceAuto   ToolSource = "auto"
	SourceSystem ToolSource = "system"
	SourceNix    ToolSource = "nix"
)

type EnvironmentConfig struct {
	ToolSources map[string]ToolSource
	UseDirenv   bool
	NixPackages []string
}

func (c EnvironmentConfig) GetToolSource(name string) ToolSource {
	if source, ok := c.ToolSources[name]; ok {
		return source
	}
	return SourceAuto
}

func (c EnvironmentConfig) Validate() error {
	for tool, source := range c.ToolSources {
		trimmed := strings.TrimSpace(tool)
		if trimmed == "" {
			return fmt.Errorf("tool name cannot be empty")
		}
		if tool != trimmed {
			return fmt.Errorf("tool name %q must not have leading or trailing whitespace", tool)
		}
		if err := source.Validate(); err != nil {
			return fmt.Errorf("invalid source for tool %q: %w", tool, err)
		}
	}

	seenPackages := make(map[string]struct{}, len(c.NixPackages))
	for _, pkg := range c.NixPackages {
		trimmed := strings.TrimSpace(pkg)
		if trimmed == "" {
			return fmt.Errorf("nix package name cannot be empty")
		}
		if pkg != trimmed {
			return fmt.Errorf("nix package name %q must not have leading or trailing whitespace", pkg)
		}
		if _, exists := seenPackages[pkg]; exists {
			return fmt.Errorf("duplicate nix package %q", pkg)
		}
		seenPackages[pkg] = struct{}{}
	}

	return nil
}

func (s ToolSource) Validate() error {
	switch s {
	case SourceAuto, SourceSystem, SourceNix:
		return nil
	default:
		return fmt.Errorf("invalid tool source %q: must be one of %q, %q, or %q", s, SourceAuto, SourceSystem, SourceNix)
	}
}
