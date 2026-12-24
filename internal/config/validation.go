package config

import (
	"fmt"
	"regexp"
)

var dockerImageTagPattern = regexp.MustCompile(
	`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`,
)

func ValidatePort(port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", port)
	}
	return nil
}

func ValidatePortConflicts(cfg ProjectConfig) error {
	usedPorts := make(map[int]string)

	if cfg.Docker {
		usedPorts[cfg.Port] = "backend"
	}

	for _, addon := range cfg.Addons {
		var (
			serviceName string
			port        int
		)

		switch addon {
		case "redis":
			serviceName = "redis"
			port = cfg.Redis.Port
		case "postgres":
			serviceName = "postgres"
			port = cfg.Postgres.Port
		case "mongodb":
			serviceName = "mongodb"
			port = cfg.Mongo.Port
		default:
			return fmt.Errorf("unsupported addon: %q", addon)
		}

		if existing, exists := usedPorts[port]; exists {
			return fmt.Errorf("port %d conflict between %s and %s", port, existing, serviceName)
		}
		usedPorts[port] = serviceName
	}

	return nil
}

func validateImageTag(tag string) error {
	if tag == "" {
		return fmt.Errorf("empty image tag")
	}
	if !dockerImageTagPattern.MatchString(tag) {
		return fmt.Errorf("invalid image tag: %s", tag)
	}
	return nil
}
