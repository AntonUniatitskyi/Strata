package generator

import (
	"errors"
	"fmt"
	"strata/internal/config"
	"strata/internal/environment"
	"strata/internal/filesystem"
	"strata/internal/infrastructure/compose"
	"strata/internal/infrastructure/nix"
	"strata/internal/provider"
	"strata/internal/secrets"
	"strata/internal/templates"
)

func Generate(cfg config.ProjectConfig, env environment.Info, registry *provider.Registry) (err error) {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("failed to generate project: %w", err)
	}
	fmt.Printf("Generating project: %s\n", cfg.Name)
	fmt.Printf("Language: %s\n", cfg.Language)
	fmt.Printf("Framework: %s\n", cfg.Framework)

	selectedProvider, err := registry.Get(cfg.Language, cfg.Framework)
	if err != nil {
		return err
	}

	plan, err := environment.BuildPlan(cfg, env)
	if err != nil {
		return fmt.Errorf("failed to build environment plan: %w", err)
	}
	fmt.Printf("Environment plan: %+v\n", plan)
	projectPath := cfg.GetPath()
	if err := filesystem.CreateProjectDir(projectPath); err != nil {
		return err
	}

	defer func() {
		if err != nil {
			if rollbackErr := filesystem.RemoveProject(projectPath); rollbackErr != nil {
				err = errors.Join(err, rollbackErr)
			}
		}
	}()

	if err := templates.GenerateDirectory(
		"templates/base",
		projectPath,
		cfg,
	); err != nil {
		return err
	}

	if plan.RequiresNix() {
		if err := nix.GenerateShell(projectPath, plan.NixPackages); err != nil {
			return err
		}
		if plan.UseDirenv {
			if err := nix.GenerateEnvrc(projectPath); err != nil {
				return err
			}
		}
	}
	projSec, err := secrets.Generate(cfg)
	if err != nil {
		return fmt.Errorf("failed to generate project secrets: %w", err)
	}
	ctx := provider.GenerationContext{
		Config:      cfg,
		Environment: env,
		ProjectPath: projectPath,
		Secrets:     projSec,
		Plan:        plan,
	}

	if cfg.Docker {
		if err := compose.GenerateEnv(&ctx); err != nil {
			return fmt.Errorf("failed to generate compose env: %w", err)
		}
		if err := compose.Generate(&ctx); err != nil {
			return fmt.Errorf("failed to generate compose: %w", err)
		}
	}

	if err := selectedProvider.Generate(&ctx); err != nil {
		return err
	}
	fmt.Println("Project generated successfully")

	return nil
}
