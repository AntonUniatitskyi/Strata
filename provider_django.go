package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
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

type DjangoEnvData struct {
	ProjectConfig
	SecretKey  string
	DBPassword string
}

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

func findDjangoDatabasesBlock(content string) (int, int, error) {
	const marker = "DATABASES = {"

	start := strings.Index(content, marker)
	if start == -1 {
		return -1, -1, errors.New("DATABASES block not found")
	}

	searchFrom := start + len(marker) - 1
	depth := 0
	for i := searchFrom; i < len(content); i++ {
		switch content[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return start, i + 1, nil
			}
		}
	}
	return -1, -1, errors.New("closing brace for DATABASES block not found")
}

func replaceDjangoDatabasesBlock(content string, replacement string) (string, error) {
	start, end, err := findDjangoDatabasesBlock(content)
	if err != nil {
		return "", err
	}
	updated := content[:start] + replacement + content[end:]
	return updated, nil
}

func configureDjangoPostgres(settingsPath string) error {
	settings, err := readFile(settingsPath)
	if err != nil {
		return fmt.Errorf("failed to read settings.py: %w", err)
	}
	postgresTmpl, err := loadTemplate("templates/backend/python-django/postgres.py.tmpl")
	if err != nil {
		return fmt.Errorf("failed to load postgres template: %w", err)
	}
	updated, err := replaceDjangoDatabasesBlock(settings, postgresTmpl)
	if err != nil {
		return fmt.Errorf("failed to replace DATABASES block: %w", err)
	}

	if err := writeFile(settingsPath, updated); err != nil {
		return fmt.Errorf("failed to write settings.py: %w", err)
	}

	return nil
}

func configureDjangoEnv(settingsPath string) error {
	settings, err := readFile(settingsPath)
	if err != nil {
		return fmt.Errorf("failed to read settings.py: %w", err)
	}
	const (
		anchor    = "from pathlib import Path"
		envImport = "from decouple import config, Csv"
	)

	updated := settings
	if !strings.Contains(updated, envImport) {
		if !strings.Contains(updated, anchor) {
			return errors.New("anchor 'from pathlib import Path' not found in settings.py")
		}
		updated = strings.Replace(updated, anchor, anchor+"\n"+envImport, 1)
	}

	updated, err = replaceDjangoSetting(updated, "SECRET_KEY", `SECRET_KEY = config("SECRET_KEY")`)
	if err != nil {
		return fmt.Errorf("failed to replace SECRET_KEY: %w", err)
	}

	updated, err = replaceDjangoSetting(updated, "DEBUG", `DEBUG = config("DEBUG", default=False, cast=bool)`)
	if err != nil {
		return fmt.Errorf("failed to replace DEBUG: %w", err)
	}

	updated, err = replaceDjangoSetting(updated, "ALLOWED_HOSTS", `ALLOWED_HOSTS = config("ALLOWED_HOSTS", default="localhost", cast=Csv())`)
	if err != nil {
		return fmt.Errorf("failed to replace ALLOWED_HOSTS: %w", err)
	}

	if err := writeFile(settingsPath, updated); err != nil {
		return fmt.Errorf("failed to write settings.py: %w", err)
	}

	return nil
}

func buildDjangoEnvData(cfg ProjectConfig) (DjangoEnvData, error) {
	data := DjangoEnvData{
		ProjectConfig: cfg,
	}
	secretKey, err := generateSecret(32)
	if err != nil {
		return data, fmt.Errorf("failed to generate secret key: %w", err)
	}
	data.SecretKey = secretKey
	if cfg.HasAddon("postgres") {
		dbPassword, err := generateSecret(24)
		if err != nil {
			return DjangoEnvData{}, fmt.Errorf("failed to generate database password: %w", err)
		}
		data.DBPassword = dbPassword
	}
	return data, nil
}

func replaceDjangoSetting(content string, name string, replacement string) (string, error) {
	lines := strings.Split(content, "\n")
	prefix := name + " = "

	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			lines[i] = replacement
			return strings.Join(lines, "\n"), nil
		}
	}

	return "", fmt.Errorf("django setting %q not found", name)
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
