package main

import (
	"fmt"
	"regexp"

	"go.yaml.in/yaml/v3"
)

type ComposeService struct {
	Image       string            `yaml:"image"`
	Ports       []string          `yaml:"ports,omitempty"`
	Environment map[string]string `yaml:"environment,omitempty"`
	Volumes     []string          `yaml:"volumes,omitempty"`
	Restart     string            `yaml:"restart,omitempty"`
}

var dockerImageTagPattern = regexp.MustCompile(
	`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`,
)

type ComposeConfig struct {
	Services map[string]ComposeService `yaml:"services"`
}

func renderCompose(cfg ComposeConfig) (string, error) {
	content, err := yaml.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to marshal compose config: %w", err)
	}
	return string(content), nil
}

func NewComposeConfig() *ComposeConfig {
	return &ComposeConfig{
		Services: make(map[string]ComposeService),
	}
}

func (cfg *ComposeConfig) AddService(name string, service ComposeService) error {
	if name == "" {
		return fmt.Errorf("empty name")
	}
	if service.Image == "" {
		return fmt.Errorf("empty image")
	}
	if _, exists := cfg.Services[name]; exists {
		return fmt.Errorf("duplicate service: %s", name)
	}
	if cfg.Services == nil {
		cfg.Services = make(map[string]ComposeService)
	}
	cfg.Services[name] = service
	return nil
}

func validateImageTag(tag string) error {
	if tag == "" {
		return fmt.Errorf("empty image tag")
	}
	if !dockerImageTagPattern.MatchString(tag) {
		return fmt.Errorf("invalid image tag: %s", tag)
	}
	return nil
}
