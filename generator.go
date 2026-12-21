package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

func Generate(cfg ProjectConfig, env EnvironmentInfo, registry *ProviderRegistry) (err error) {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("failed to generate project: %w", err)
	}
	fmt.Printf("Generating project: %s\n", cfg.Name)
	fmt.Printf("Language: %s\n", cfg.Language)
	fmt.Printf("Framework: %s\n", cfg.Framework)

	provider, err := registry.Get(cfg.Language, cfg.Framework)
	if err != nil {
		return err
	}

	projectPath := cfg.GetPath()
	if err := createProjectDir(projectPath); err != nil {
		return err
	}

	defer func() {
		if err != nil {
			if rollbackErr := removeProject(projectPath); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
		}
	}()

	backendApp := filepath.Join(projectPath, "backend", "app")

	if err := createDirectory(backendApp); err != nil {
		return err
	}

	if err := generateDirectory(
		"templates/base",
		projectPath,
		cfg,
	); err != nil {
		return err
	}
	ctx := GenerationContext{
		Config:      cfg,
		Environment: env,
		ProjectPath: projectPath,
	}
	if err := provider.Generate(&ctx); err != nil {
		return err
	}
	fmt.Println("Project generated successfully")

	return nil
}
