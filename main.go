package main

import (
	"fmt"
	"os"
	"strata/internal/config"
	"strata/internal/environment"
	"strata/internal/provider"
)

func main() {
	registry := provider.NewRegistry()

	if err := registry.Register(DjangoProvider{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := registry.Register(FastAPIProvider{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	env := environment.DetectEnvironment()

	cfg := config.ProjectConfig{
		Name:      "strata-demo",
		Language:  "python",
		Framework: "django",
		Port:      8000,
		Docker:    true,
		NixOS:     env.IsNixOS,
		Addons:    []string{"postgres", "redis", "mongodb"},
		Python: config.PythonConfig{
			VenvName: "env",
		},
		Django: config.DjangoConfig{
			ModuleName: "core",
			FlatLayout: true,
			Apps:       []string{"users", "products", "orders"},
			EnableDRF:  true,
		},
		Redis:    config.DefaultRedisConfig(),
		Postgres: config.DefaultPostgresConfig(),
		Mongo:    config.DefaultMongoConfig(),
		Mode:     config.ModeBackend,
	}

	if err := Generate(cfg, env, registry); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
