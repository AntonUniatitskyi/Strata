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
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}
	return nil
}

func removeProject(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("failed to remove project directory %s: %w", path, err)
	}
	return nil
}
