package django

import (
	"errors"
	"fmt"
	"strata/internal/filesystem"
	"strata/internal/templates"
	"strings"
)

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
	content, err := filesystem.ReadFile(settingsPath)
	if err != nil {
		return err
	}
	endIndex, err := findInstalledAppsEnd(content)
	if err != nil {
		return err
	}
	appStr := formatDjangoApps(apps)
	result := content[:endIndex] + appStr + content[endIndex:]
	return filesystem.WriteFile(settingsPath, result)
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

func configureDjangoEnv(settingsPath string) error {
	settings, err := filesystem.ReadFile(settingsPath)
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

	if err := filesystem.WriteFile(settingsPath, updated); err != nil {
		return fmt.Errorf("failed to write settings.py: %w", err)
	}

	return nil
}

func configureDjangoPostgres(settingsPath string) error {
	settings, err := filesystem.ReadFile(settingsPath)
	if err != nil {
		return fmt.Errorf("failed to read settings.py: %w", err)
	}
	postgresTmpl, err := templates.LoadTemplate("templates/backend/python-django/postgres.py.tmpl")
	if err != nil {
		return fmt.Errorf("failed to load postgres template: %w", err)
	}
	updated, err := replaceDjangoDatabasesBlock(settings, postgresTmpl)
	if err != nil {
		return fmt.Errorf("failed to replace DATABASES block: %w", err)
	}

	if err := filesystem.WriteFile(settingsPath, updated); err != nil {
		return fmt.Errorf("failed to write settings.py: %w", err)
	}

	return nil
}

func configureDjangoRedis(settingsPath string) error {
	settings, err := filesystem.ReadFile(settingsPath)
	if err != nil {
		return fmt.Errorf("failed to read settings.py: %w", err)
	}
	if strings.Contains(settings, "CACHES = {") {
		return errors.New("CACHES block already exists in settings.py")
	}
	redisTmpl, err := templates.LoadTemplate("templates/backend/python-django/redis.py.tmpl")
	if err != nil {
		return fmt.Errorf("failed to load redis template: %w", err)
	}
	updated := strings.TrimRight(settings, "\n") + "\n\n" + redisTmpl

	return filesystem.WriteFile(settingsPath, updated)
}
