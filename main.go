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
		Framework: "fastapi",
		Port:      8000,
		Docker:    true,
		NixOS:     env.IsNixOS,
		Addons:    []string{"postgres", "redis"},
	}

	if err := Generate(cfg, env, registry); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
