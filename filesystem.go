package main

import (
	"fmt"
	"os"
)

func createProjectDir(path string) error {
	if err := os.Mkdir(path, 0755); err != nil {
		return fmt.Errorf("failed to create project directory %s: %w", path, err)
	}

	return nil
}

func createDirectory(path string) error {
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("failed to create project directory %s: %w", path, err)
	}
	return nil
}

func writeFile(path string, content string) error {
	return writeFileWithMode(path, content, 0644)
}

func removeProject(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("failed to remove project directory %s: %w", path, err)
	}
	return nil
}

func readFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return string(content), nil
}

func writeFileWithMode(path string, content string, mode os.FileMode) error {
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}
	return nil
}

func appendFile(path string, content string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return fmt.Errorf("failed to open file %q for appending: %w", path, err)
	}

	if _, err := file.WriteString(content); err != nil {
		_ = file.Close()
		return fmt.Errorf("failed to append to file %q: %w", path, err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("failed to close file %q: %w", path, err)
	}

	return nil
}
