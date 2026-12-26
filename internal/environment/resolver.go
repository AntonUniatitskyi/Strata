package environment

import (
	"fmt"
	"strata/internal/config"
)

func ResolveToolSource(
	name string,
	source config.ToolSource,
	env Info,
) (config.ToolSource, error) {
	if err := source.Validate(); err != nil {
		return "", fmt.Errorf("resolve tool %q: %w", name, err)
	}

	available := env.Tools[name].Available

	switch source {
	case config.SourceAuto:
		if available {
			return config.SourceSystem, nil
		}
		if name == "docker" {
			return "", fmt.Errorf("tool %q is not found in PATH and only supports system source", name)
		}
		if env.HasNix {
			return config.SourceNix, nil
		}
		return "", fmt.Errorf("tool %q is not found in PATH and nix is not available", name)

	case config.SourceSystem:
		if available {
			return config.SourceSystem, nil
		}
		return "", fmt.Errorf("tool %q is not found in PATH", name)

	case config.SourceNix:
		if name == "docker" {
			return "", fmt.Errorf("tool %q only supports system source, not nix", name)
		}
		if env.HasNix {
			return config.SourceNix, nil
		}
		return "", fmt.Errorf("tool %q requires nix, but nix is not available", name)

	default:
		return "", fmt.Errorf("unsupported tool source %q for tool %q", source, name)
	}
}
