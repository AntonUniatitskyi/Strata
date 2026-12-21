package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
)

var venvNamePattern = regexp.MustCompile(`^\.?[a-zA-Z0-9_-]+$`)

func createVenv(workDir string, pythonPath string, venvName string) error {
	return runCommand(workDir, pythonPath, "-m", "venv", venvName)
}

func venvPythonPath(workDir string, venvName string) (string, error) {
	var relPath string
	if runtime.GOOS == "windows" {
		relPath = filepath.Join(workDir, venvName, "Scripts", "python.exe")
	} else {
		relPath = filepath.Join(workDir, venvName, "bin", "python")
	}

	absPath, err := filepath.Abs(relPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve absolute path for venv python: %w", err)
	}
	return absPath, nil
}

func installPythonPackages(workDir string, pythonPath string, packages ...string) error {
	if len(packages) == 0 {
		return nil
	}

	args := append([]string{"-m", "pip", "install"}, packages...)
	return runCommand(workDir, pythonPath, args...)
}

func (cfg PythonConfig) Validate() error {
	if cfg.VenvName == "" {
		return errors.New("venv name is required")
	}

	if !venvNamePattern.MatchString(cfg.VenvName) {
		return fmt.Errorf("invalid venv name %q", cfg.VenvName)
	}

	return nil
}

func generateRequirements(workDir string, pythonPath string) error {
	out, err := captureStdout(workDir, pythonPath, "-m", "pip", "freeze")
	if err != nil {
		return fmt.Errorf("failed to freeze python dependencies: %w", err)
	}
	return writeFile(filepath.Join(workDir, "requirements.txt"), out+"\n")
}
