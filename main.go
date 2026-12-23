package main

import (
	"fmt"
	"os"
)

func main() {
	registry := NewProviderRegistry()

	if err := registry.Register(DjangoProvider{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := registry.Register(FastAPIProvider{}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	env := DetectEnvironment()

	cfg := ProjectConfig{
		Name:      "strata-demo",
		Language:  "python",
		Framework: "django",
		Port:      8000,
		Docker:    true,
		NixOS:     env.IsNixOS,
		Addons:    []string{"postgres", "redis", "mongodb"},
		Python: PythonConfig{
			VenvName: "env",
		},
		Django: DjangoConfig{
			ModuleName: "core",
			FlatLayout: true,
			Apps:       []string{"users", "products", "orders"},
			EnableDRF:  true,
		},
		Redis:    DefaultRedisConfig(),
		Postgres: DefaultPostgresConfig(),
		Mongo:    DefaultMongoConfig(),
		Mode:     ModeBackend,
	}

	if err := Generate(cfg, env, registry); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
