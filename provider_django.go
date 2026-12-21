package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var djangoModulePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func (cfg DjangoConfig) Validate() error {
	if cfg.ModuleName == "" {
		return errors.New("django module name is required")
	}

	if !djangoModulePattern.MatchString(cfg.ModuleName) {
		return fmt.Errorf("invalid django module name %q", cfg.ModuleName)
	}

	seen := make(map[string]bool)
	for _, app := range cfg.Apps {
		if app == "" {
			return errors.New("django app name cannot be empty")
		}
		if !djangoModulePattern.MatchString(app) {
			return fmt.Errorf("invalid django app name %q", app)
		}
		if app == cfg.ModuleName {
			return fmt.Errorf("django app name %q cannot match module name", app)
		}
		if seen[app] {
			return fmt.Errorf("duplicate django app: %s", app)
		}
		seen[app] = true
	}

	return nil
}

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

func formatDjangoApps(apps []string) string {
	if len(apps) == 0 {
		return ""
	}
	var b strings.Builder
	for _, app := range apps {
		b.WriteString(fmt.Sprintf("    %q,\n", app))
	}
	return b.String()
}

func findInstalledAppsEnd(content string) (int, error) {
	const marker = "INSTALLED_APPS = ["
	start := strings.Index(content, marker)
	if start == -1 {
		return -1, errors.New("INSTALLED_APPS block not found")
	}
	searchFrom := start + len(marker)
	relEnd := strings.Index(content[searchFrom:], "]")
	if relEnd == -1 {
		return -1, errors.New("closing bracket for INSTALLED_APPS not found")
	}
	return searchFrom + relEnd, nil
}

func registerDjangoApps(settingsPath string, apps []string) error {
	if len(apps) == 0 {
		return nil
	}
	content, err := readFile(settingsPath)
	if err != nil {
		return err
	}
	endIndex, err := findInstalledAppsEnd(content)
	if err != nil {
		return err
	}
	appStr := formatDjangoApps(apps)
	result := content[:endIndex] + appStr + content[endIndex:]
	return writeFile(settingsPath, result)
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

	if err := installPythonPackages(backendDir, venvPython, "django"); err != nil {
		return fmt.Errorf("failed to install django: %w", err)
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

	if err := registerDjangoApps(settingPath, ctx.Config.Django.Apps); err != nil {
		return fmt.Errorf("failed to register django apps: %w", err)
	}
	if err := generateRequirements(backendDir, venvPython); err != nil {
		return fmt.Errorf("failed to generate requirements: %w", err)
	}
	return nil
}
