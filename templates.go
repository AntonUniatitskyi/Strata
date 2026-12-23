package main

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed all:templates
var templateFS embed.FS

func renderTemplate(source string, data any) (string, error) {
	tmpl, err := template.New("project").Parse(source)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	return buffer.String(), nil
}

func loadTemplate(path string) (string, error) {
	content, err := templateFS.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read template %s: %w", path, err)
	}
	return string(content), nil
}

func generateFromTemplate(sourcePath string, destinationPath string, data any) error {
	return generateFromTemplateWithMode(sourcePath, destinationPath, data, 0644)
}

func generateDirectory(sourceRoot string, destinationRoot string, data any) error {
	return fs.WalkDir(templateFS, sourceRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == sourceRoot {
			return createDirectory(destinationRoot)
		}
		relPath := strings.TrimPrefix(path, sourceRoot+"/")
		destPath := filepath.Join(destinationRoot, filepath.FromSlash(relPath))
		if d.IsDir() {
			return createDirectory(destPath)
		}
		if strings.HasSuffix(path, ".tmpl") {
			destPath = strings.TrimSuffix(destPath, ".tmpl")
			return generateFromTemplate(path, destPath, data)
		}
		content, err := templateFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}
		return writeFile(destPath, string(content))
	})
}

func generateFromTemplateWithMode(source string, destination string, data any, mode os.FileMode) error {
	tmpl, err := loadTemplate(source)
	if err != nil {
		return err
	}
	content, err := renderTemplate(tmpl, data)
	if err != nil {
		return err
	}
	return writeFileWithMode(destination, content, mode)
}

func appendFromTemplate(sourcePath, destinationPath string, data any) error {
	tmpl, err := loadTemplate(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to load template %s: %w", sourcePath, err)
	}
	content, err := renderTemplate(tmpl, data)
	if err != nil {
		return fmt.Errorf("failed to render template %s: %w", sourcePath, err)
	}
	return appendFile(destinationPath, "\n"+content)
}
