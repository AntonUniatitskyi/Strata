package main

import (
	"fmt"
	"os"
	"strata/internal/config"
	"strata/internal/environment"
	"strata/internal/generator"
	"strata/internal/provider"
	"strata/internal/provider/django"
	"strata/internal/provider/fastapi"
)

func main() {
	registry := provider.NewRegistry()

	if err := registry.Register(django.Provider{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := registry.Register(fastapi.Provider{}); err != nil {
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
		Environment: config.EnvironmentConfig{
			ToolSources: map[string]config.ToolSource{
				"python": config.SourceSystem,
			},
			NixPackages: []string{"gcc", "pkg-config"},
			UseDirenv:   true,
		},
	}

	if err := generator.Generate(cfg, env, registry); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
