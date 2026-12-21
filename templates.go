package main

import (
	"bytes"
	"embed"
	"fmt"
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
	tmpl, err := loadTemplate(sourcePath)
	if err != nil {
		return err
	}
	content, err := renderTemplate(tmpl, data)
	if err != nil {
		return err
	}
	return writeFile(destinationPath, content)
}
