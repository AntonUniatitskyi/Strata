package django

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strata/internal/config"
	"strata/internal/filesystem"
	"strata/internal/provider"
	"strata/internal/python"
)

type Provider struct{}

var _ provider.Provider = Provider{}

func (p Provider) Name() string {
	return "django"
}

func (p Provider) Language() string {
	return "python"
}

func djangoWorkDir(backendDir string, cfg config.DjangoConfig) string {
	if !cfg.FlatLayout {
		return filepath.Join(backendDir, cfg.ModuleName)
	}
	return backendDir
}

func (p Provider) Generate(ctx *provider.GenerationContext) error {
	pythonPath, err := ctx.ResolveTool("python")
	if err != nil {
		return fmt.Errorf("failed to resolve python interpreter: %w", err)
	}
	fmt.Printf("Python interpreter: %s\n", pythonPath)

	fmt.Printf("Generating %s project (%s)...\n", p.Name(), p.Language())
	fmt.Printf("Name: %s\n", ctx.Config.Name)
	fmt.Printf("Path: %s\n", ctx.ProjectPath)
	fmt.Printf("Port: %d\n", ctx.Config.Port)

	backendDir := ctx.BackendPath()
	if backendDir == "" {
		return errors.New("backend path is not available")
	}
	if err := filesystem.CreateDirectory(backendDir); err != nil {
		return err
	}

	if err := python.CreateVenv(ctx, backendDir, pythonPath, ctx.Config.Python.VenvName); err != nil {
		return fmt.Errorf("failed to create virtual environment: %w", err)
	}
	venvPython, err := python.VenvPythonPath(backendDir, ctx.Config.Python.VenvName)
	if err != nil {
		return fmt.Errorf("failed to get venv python path: %w", err)
	}

	packages := []string{"django", "python-decouple"}
	if ctx.Config.Django.EnableDRF {
		packages = append(packages, "djangorestframework")
	}
	if ctx.Config.HasAddon("postgres") {
		packages = append(packages, "psycopg[binary]")
	}
	if ctx.Config.HasAddon("redis") {
		packages = append(packages, "django-redis")
	}

	if err := python.InstallPythonPackages(ctx, backendDir, venvPython, packages...); err != nil {
		return fmt.Errorf("failed to install python packages: %w", err)
	}

	args := []string{"-m", "django", "startproject", ctx.Config.Django.ModuleName}
	if ctx.Config.Django.FlatLayout {
		args = append(args, ".")
	}
	if err := ctx.RunCommand(backendDir, venvPython, args...); err != nil {
		return fmt.Errorf("failed to create django project: %w", err)
	}

	djWorkDir := djangoWorkDir(backendDir, ctx.Config.Django)
	for _, app := range ctx.Config.Django.Apps {
		if err := ctx.RunCommand(djWorkDir, venvPython, "manage.py", "startapp", app); err != nil {
			return fmt.Errorf("failed to create django app %q: %w", app, err)
		}
	}
	settingPath := filepath.Join(djWorkDir, ctx.Config.Django.ModuleName, "settings.py")

	djgApps := slices.Clone(ctx.Config.Django.Apps)
	if ctx.Config.Django.EnableDRF {
		djgApps = append(djgApps, "rest_framework")
	}
	if err := registerDjangoApps(settingPath, djgApps); err != nil {
		return fmt.Errorf("failed to register django apps: %w", err)
	}
	if err := configureDjangoEnv(settingPath); err != nil {
		return fmt.Errorf("failed to configure Django environment: %w", err)
	}

	if ctx.Config.HasAddon("postgres") {
		if err := configureDjangoPostgres(settingPath); err != nil {
			return fmt.Errorf("failed to configure Django postgres: %w", err)
		}
	}
	if ctx.Config.HasAddon("redis") {
		if err := configureDjangoRedis(settingPath); err != nil {
			return fmt.Errorf("failed to configure Django redis: %w", err)
		}
	}
	if err := generateDjangoEnv(ctx); err != nil {
		return fmt.Errorf("failed to generate Django environment: %w", err)
	}
	if err := python.GenerateRequirements(ctx, backendDir, venvPython); err != nil {
		return fmt.Errorf("failed to generate requirements: %w", err)
	}
	if ctx.Config.Docker {
		if err := generateDjangoDockerFiles(ctx, venvPython); err != nil {
			return fmt.Errorf("failed to generate Django Docker files: %w", err)
		}
	}
	return nil
}
