package templates

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strata/internal/filesystem"
	"strings"
	"text/template"
)

//go:embed all:templates
var templateFS embed.FS

func RenderTemplate(source string, data any) (string, error) {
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

func LoadTemplate(path string) (string, error) {
	content, err := templateFS.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read template %s: %w", path, err)
	}
	return string(content), nil
}

func GenerateFromTemplate(sourcePath string, destinationPath string, data any) error {
	return GenerateFromTemplateWithMode(sourcePath, destinationPath, data, 0644)
}

func GenerateDirectory(sourceRoot string, destinationRoot string, data any) error {
	return fs.WalkDir(templateFS, sourceRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == sourceRoot {
			return filesystem.CreateDirectory(destinationRoot)
		}
		relPath := strings.TrimPrefix(path, sourceRoot+"/")
		destPath := filepath.Join(destinationRoot, filepath.FromSlash(relPath))
		if d.IsDir() {
			return filesystem.CreateDirectory(destPath)
		}
		if strings.HasSuffix(path, ".tmpl") {
			destPath = strings.TrimSuffix(destPath, ".tmpl")
			return GenerateFromTemplate(path, destPath, data)
		}
		content, err := templateFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}
		return filesystem.WriteFile(destPath, string(content))
	})
}

func GenerateFromTemplateWithMode(source string, destination string, data any, mode os.FileMode) error {
	tmpl, err := LoadTemplate(source)
	if err != nil {
		return err
	}
	content, err := RenderTemplate(tmpl, data)
	if err != nil {
		return err
	}
	return filesystem.WriteFileWithMode(destination, content, mode)
}

func AppendFromTemplate(sourcePath, destinationPath string, data any) error {
	tmpl, err := LoadTemplate(sourcePath)
	if err != nil {
		return fmt.Errorf("failed to load template %s: %w", sourcePath, err)
	}
	content, err := RenderTemplate(tmpl, data)
	if err != nil {
		return fmt.Errorf("failed to render template %s: %w", sourcePath, err)
	}
	return filesystem.AppendFile(destinationPath, "\n"+content)
}
