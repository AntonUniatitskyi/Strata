package main

import (
	"fmt"
	"path/filepath"
	"strata/internal/provider"
	"strata/internal/templates"
)

func generateComposeEnv(ctx *provider.GenerationContext) error {
	if err := templates.GenerateFromTemplateWithMode(
		"templates/infrastructure/compose/.env.tmpl",
		filepath.Join(ctx.ProjectPath, ".env"),
		ctx,
		0600); err != nil {
		return fmt.Errorf("failed to generate compose .env: %w", err)
	}
	if err := templates.GenerateFromTemplate(
		"templates/infrastructure/compose/.env.example.tmpl",
		filepath.Join(ctx.ProjectPath, ".env.example"),
		ctx); err != nil {
		return fmt.Errorf("failed to generate compose .env.example: %w", err)
	}
	return nil
}
