package django

import (
	"errors"
	"fmt"
	"path/filepath"
	"strata/internal/config"
	"strata/internal/provider"
	"strata/internal/python"
	"strata/internal/templates"
)

type DjangoDockerData struct {
	config.ProjectConfig
	PythonVersion string
}

func buildDjangoDockerData(ctx *provider.GenerationContext, venvPython string) (DjangoDockerData, error) {
	output, err := ctx.CaptureStdout(
		ctx.BackendPath(),
		venvPython,
		"--version",
	)
	pythonVersion, err := python.ParseVersion(output)
	if err != nil {
		return DjangoDockerData{}, fmt.Errorf("failed to parse python version: %w", err)
	}

	return DjangoDockerData{
		ProjectConfig: ctx.Config,
		PythonVersion: pythonVersion,
	}, nil
}

func generateDjangoDockerFiles(ctx *provider.GenerationContext, venvPython string) error {
	data, err := buildDjangoDockerData(ctx, venvPython)
	if err != nil {
		return fmt.Errorf("failed to build Django Docker data: %w", err)
	}

	backendDir := ctx.BackendPath()
	if backendDir == "" {
		return errors.New("backend path is not available")
	}

	if err := templates.GenerateFromTemplate(
		"templates/backend/python-django/Dockerfile.tmpl",
		filepath.Join(backendDir, "Dockerfile"),
		data,
	); err != nil {
		return fmt.Errorf("failed to generate Django Dockerfile: %w", err)
	}

	if err := templates.GenerateFromTemplate(
		"templates/backend/python-django/.dockerignore.tmpl",
		filepath.Join(backendDir, ".dockerignore"),
		data,
	); err != nil {
		return fmt.Errorf("failed to generate Django .dockerignore: %w", err)
	}

	return nil
}
