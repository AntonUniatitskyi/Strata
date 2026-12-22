package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
)

type DjangoProvider struct{}

var _ Provider = DjangoProvider{}

func (p DjangoProvider) Name() string {
	return "django"
}

func (p DjangoProvider) Language() string {
	return "python"
}

func djangoWorkDir(backendDir string, cfg DjangoConfig) string {
	if !cfg.FlatLayout {
		return filepath.Join(backendDir, cfg.ModuleName)
	}
	return backendDir
}

func (p DjangoProvider) Generate(ctx *GenerationContext) error {
	python, ok := ctx.Environment.Tools["python"]
	if !ok || !python.Available {
		return errors.New("python interpreter is not available")
	}
	fmt.Printf("Python interpreter: %s\n", python.Path)

	fmt.Printf("Generating %s project (%s)...\n", p.Name(), p.Language())
	fmt.Printf("Name: %s\n", ctx.Config.Name)
	fmt.Printf("Path: %s\n", ctx.ProjectPath)
	fmt.Printf("Port: %d\n", ctx.Config.Port)

	backendDir := filepath.Join(ctx.ProjectPath, "backend")
	if err := createDirectory(backendDir); err != nil {
		return err
	}

	if err := createVenv(backendDir, python.Path, ctx.Config.Python.VenvName); err != nil {
		return fmt.Errorf("failed to create virtual environment: %w", err)
	}
	venvPython, err := venvPythonPath(backendDir, ctx.Config.Python.VenvName)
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

	if err := installPythonPackages(backendDir, venvPython, packages...); err != nil {
		return fmt.Errorf("failed to install python packages: %w", err)
	}

	args := []string{"-m", "django", "startproject", ctx.Config.Django.ModuleName}
	if ctx.Config.Django.FlatLayout {
		args = append(args, ".")
	}
	if err := runCommand(backendDir, venvPython, args...); err != nil {
		return fmt.Errorf("failed to create django project: %w", err)
	}

	djWorkDir := djangoWorkDir(backendDir, ctx.Config.Django)
	for _, app := range ctx.Config.Django.Apps {
		if err := runCommand(djWorkDir, venvPython, "manage.py", "startapp", app); err != nil {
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
	if err := generateFromTemplate("templates/backend/python-django/.env.example.tmpl", filepath.Join(backendDir, ".env.example"), &ctx.Config); err != nil {
		return fmt.Errorf("failed to generate Django environment: %w", err)
	}
	envData, err := buildDjangoEnvData(ctx.Config)
	if err != nil {
		return fmt.Errorf("failed to build Django env data: %w", err)
	}
	if err := generateFromTemplateWithMode(
		"templates/backend/python-django/.env.tmpl",
		filepath.Join(backendDir, ".env"),
		&envData,
		0600,
	); err != nil {
		return fmt.Errorf("failed to generate .env file: %w", err)
	}
	if err := generateRequirements(backendDir, venvPython); err != nil {
		return fmt.Errorf("failed to generate requirements: %w", err)
	}
	return nil
}
