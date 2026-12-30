package python

import (
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strata/internal/filesystem"
	"strings"
)

type CommandRunner interface {
	RunCommand(workDir string, name string, args ...string) error
	CaptureStdout(workDir string, name string, args ...string) (string, error)
}

func CreateVenv(runner CommandRunner, workDir string, pythonPath string, venvName string) error {
	return runner.RunCommand(workDir, pythonPath, "-m", "venv", venvName)
}

func VenvPythonPath(workDir string, venvName string) (string, error) {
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

func InstallPythonPackages(runner CommandRunner, workDir string, pythonPath string, packages ...string) error {
	if len(packages) == 0 {
		return nil
	}

	args := append([]string{"-m", "pip", "install"}, packages...)
	return runner.RunCommand(workDir, pythonPath, args...)
}

func GenerateRequirements(runner CommandRunner, workDir string, pythonPath string) error {
	out, err := runner.CaptureStdout(workDir, pythonPath, "-m", "pip", "freeze")
	if err != nil {
		return fmt.Errorf("failed to freeze python dependencies: %w", err)
	}
	return filesystem.WriteFile(filepath.Join(workDir, "requirements.txt"), out+"\n")
}

var pythonVersionPattern = regexp.MustCompile(`^Python\s+(\d+\.\d+)\.\d+$`)

func ParseVersion(version string) (string, error) {
	trimmed := strings.TrimSpace(version)
	if trimmed == "" {
		return "", fmt.Errorf("python version is empty")
	}

	matches := pythonVersionPattern.FindStringSubmatch(trimmed)
	if len(matches) < 2 {
		return "", fmt.Errorf("invalid python version format: %q", version)
	}

	return matches[1], nil
}
