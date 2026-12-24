package django

import (
	"fmt"
	"path/filepath"
	"strata/internal/config"
	"strata/internal/provider"
	"strata/internal/templates"
)

type DjangoEnvData struct {
	config.ProjectConfig
	SecretKey  string
	DBPassword string
}

func buildDjangoEnvData(ctx *provider.GenerationContext) DjangoEnvData {
	return DjangoEnvData{
		ProjectConfig: ctx.Config,
		SecretKey:     ctx.Secrets.SecretKey,
		DBPassword:    ctx.Secrets.PostgresPassword,
	}
}

func generateDjangoEnv(ctx *provider.GenerationContext) error {
	backendDir := ctx.BackendPath()
	envData := buildDjangoEnvData(ctx)

	if ctx.Config.Mode == config.ModeBackend && ctx.Config.Docker {
		if err := templates.AppendFromTemplate(
			"templates/backend/python-django/.env.tmpl",
			filepath.Join(backendDir, ".env"),
			&envData,
		); err != nil {
			return fmt.Errorf("failed to append Django env: %w", err)
		}

		if err := templates.AppendFromTemplate(
			"templates/backend/python-django/.env.example.tmpl",
			filepath.Join(backendDir, ".env.example"),
			&ctx.Config,
		); err != nil {
			return fmt.Errorf("failed to append Django env example: %w", err)
		}

		return nil
	}

	if err := templates.GenerateFromTemplateWithMode(
		"templates/backend/python-django/.env.tmpl",
		filepath.Join(backendDir, ".env"),
		&envData,
		0600,
	); err != nil {
		return fmt.Errorf("failed to generate Django env: %w", err)
	}

	if err := templates.GenerateFromTemplate(
		"templates/backend/python-django/.env.example.tmpl",
		filepath.Join(backendDir, ".env.example"),
		&ctx.Config,
	); err != nil {
		return fmt.Errorf("failed to generate Django env example: %w", err)
	}

	return nil
}
