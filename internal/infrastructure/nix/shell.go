package nix

import (
	"fmt"
	"path/filepath"
	"strata/internal/filesystem"
	"strata/internal/templates"
)

type ShellData struct {
	NixPackages []string
}

func GenerateShell(projectPath string, packages []string) error {
	for _, pkg := range packages {
		if err := ValidatePackageName(pkg); err != nil {
			return fmt.Errorf("failed to validate nix package: %w", err)
		}
	}

	data := ShellData{
		NixPackages: packages,
	}

	outputPath := filepath.Join(projectPath, "shell.nix")
	if err := templates.GenerateFromTemplate(
		"templates/infrastructure/nix/shell.nix.tmpl",
		outputPath,
		data,
	); err != nil {
		return fmt.Errorf("failed to generate shell.nix: %w", err)
	}

	return nil
}

func GenerateEnvrc(projectPath string) error {
	outputPath := filepath.Join(projectPath, ".envrc")
	if err := filesystem.WriteFile(outputPath, "use nix\n"); err != nil {
		return fmt.Errorf("failed to write .envrc: %w", err)
	}
	return nil
}
