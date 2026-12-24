package executor

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func RunCommand(workDir string, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = workDir
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command %s %v failed: %w", name, args, err)
	}
	return nil
}

func CaptureCommand(workDir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(output)),
			fmt.Errorf("command %s failed: %w", name, err)
	}

	return strings.TrimSpace(string(output)), nil
}

func FindCommand(names ...string) (string, error) {
	for _, name := range names {
		path, err := exec.LookPath(name)
		if err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("none of the commands found: %v", names)
}

func CaptureStdout(workDir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = workDir
	cmd.Stderr = os.Stderr

	output, err := cmd.Output()
	if err != nil {
		return strings.TrimSpace(string(output)),
			fmt.Errorf("command %s failed: %w", name, err)
	}

	return strings.TrimSpace(string(output)), nil
}
