package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

func Generate(cfg ProjectConfig) (err error) {
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("failed to generate project: %w", err)
	}
	fmt.Printf("Generating project: %s\n", cfg.Name)
	fmt.Printf("Language: %s\n", cfg.Language)
	fmt.Printf("Framework: %s\n", cfg.Framework)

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

	readmePath := filepath.Join(projectPath, "README.md")
	if err := generateFromTemplate(
		"templates/README.md.tmpl", readmePath, cfg,
	); err != nil {
		return err
	}

	gitignorePath := filepath.Join(projectPath, ".gitignore")
	if err := generateFromTemplate(
		"templates/.gitignore.tmpl", gitignorePath, cfg,
	); err != nil {
		return err
	}
	fmt.Println("Project generated successfully")

	return nil
}
