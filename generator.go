package main

import (
	"fmt"
	"path/filepath"
)

func Generate(cfg ProjectConfig) error {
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

	backendApp := filepath.Join(projectPath, "backend", "app")

	if err := createDirectory(backendApp); err != nil {
		return err
	}

	readmePath := filepath.Join(projectPath, "README.md")
	content := fmt.Sprintf(
		"# %s\n\nLanguage: %s\nFramework: %s\n",
		cfg.Name,
		cfg.Language,
		cfg.Framework,
	)
	if err := writeFile(readmePath, content); err != nil {
		return err
	}

	gitignorePath := filepath.Join(projectPath, ".gitignore")
	gitignoreContent := ".env\n__pycache__/\n.venv/\n"
	if err := writeFile(gitignorePath, gitignoreContent); err != nil {
		return err
	}

	fmt.Println("Project generated successfully")

	return nil
}
