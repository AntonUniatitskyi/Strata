package main

import (
	"fmt"
	"path/filepath"
	"strata/internal/config"
	"strata/internal/filesystem"
	"strata/internal/provider"
	"strings"
)

func buildComposeConfig(ctx *provider.GenerationContext) (*ComposeConfig, error) {
	cfg := NewComposeConfig()

	if ctx.Config.Framework == "django" &&
		(ctx.Config.Mode == config.ModeBackend || ctx.Config.Mode == config.ModeFullstack) {

		if err := cfg.AddService("backend", buildDjangoService(ctx.Config)); err != nil {
			return nil, fmt.Errorf("failed to add Django service: %w", err)
		}
	}
	const (
		postgresPasswordRef = "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}"
		mongoPasswordRef    = "${MONGO_PASSWORD:?MONGO_PASSWORD is required}"
	)

	for _, addon := range ctx.Config.Addons {
		var (
			serviceName string
			service     ComposeService
		)

		switch addon {
		case "redis":
			serviceName = "redis"
			service = buildRedisService(ctx.Config.Redis)
		case "postgres":
			serviceName = "postgres"
			service = buildPostgresService(ctx.Config.Postgres, postgresPasswordRef)
		case "mongodb":
			serviceName = "mongodb"
			service = buildMongoService(ctx.Config.Mongo, mongoPasswordRef)
		default:
			return nil, fmt.Errorf("unsupported infrastructure addon: %q", addon)
		}

		if err := cfg.AddService(serviceName, service); err != nil {
			return nil, fmt.Errorf("failed to add %s service to compose config: %w", serviceName, err)
		}
		for _, volume := range service.Volumes {
			volumeName, _, found := strings.Cut(volume, ":")
			if !found || volumeName == "" {
				return nil, fmt.Errorf("invalid volume %q for service %s", volume, serviceName)
			}

			if err := cfg.AddVolume(volumeName); err != nil {
				return nil, fmt.Errorf("failed to add volume %q for service %s: %w", volumeName, serviceName, err)
			}
		}
	}

	return cfg, nil
}

func generateCompose(ctx *provider.GenerationContext) error {
	conf, err := buildComposeConfig(ctx)
	if err != nil {
		return fmt.Errorf("failed to build compose config: %w", err)
	}

	content, err := renderCompose(*conf)
	if err != nil {
		return fmt.Errorf("failed to render compose config: %w", err)
	}

	composePath := filepath.Join(ctx.ProjectPath, "compose.yaml")
	if err := filesystem.WriteFile(composePath, content); err != nil {
		return fmt.Errorf("failed to write compose.yaml: %w", err)
	}

	return nil
}
