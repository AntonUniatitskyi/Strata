package main

import (
	"fmt"
	"regexp"

	"go.yaml.in/yaml/v3"
)

type ComposeService struct {
	Image       string                       `yaml:"image,omitempty"`
	Ports       []string                     `yaml:"ports,omitempty"`
	Environment map[string]string            `yaml:"environment,omitempty"`
	Volumes     []string                     `yaml:"volumes,omitempty"`
	Restart     string                       `yaml:"restart,omitempty"`
	Healthcheck *ComposeHealthcheck          `yaml:"healthcheck,omitempty"`
	Build       *ComposeBuild                `yaml:"build,omitempty"`
	EnvFile     []string                     `yaml:"env_file,omitempty"`
	DependsOn   map[string]ComposeDependency `yaml:"depends_on,omitempty"`
}

type ComposeBuild struct {
	Context    string `yaml:"context"`
	Dockerfile string `yaml:"dockerfile,omitempty"`
}

type ComposeDependency struct {
	Condition string `yaml:"condition"`
}

type ComposeHealthcheck struct {
	Test        []string `yaml:"test"`
	Interval    string   `yaml:"interval"`
	Timeout     string   `yaml:"timeout"`
	Retries     int      `yaml:"retries"`
	StartPeriod string   `yaml:"start_period"`
}

var dockerImageTagPattern = regexp.MustCompile(
	`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`,
)

type ComposeConfig struct {
	Services map[string]ComposeService `yaml:"services"`
	Volumes  map[string]struct{}       `yaml:"volumes,omitempty"`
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
		Volumes:  make(map[string]struct{}),
	}
}

func (cfg *ComposeConfig) AddService(name string, service ComposeService) error {
	if name == "" {
		return fmt.Errorf("empty name")
	}
	if service.Image == "" && service.Build == nil {
		return fmt.Errorf("service must specify either image or build")
	}

	if service.Build != nil && service.Build.Context == "" {
		return fmt.Errorf("build context is required")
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

func (cfg *ComposeConfig) AddVolume(name string) error {
	if name == "" {
		return fmt.Errorf("empty volume name")
	}
	if _, exists := cfg.Volumes[name]; exists {
		return fmt.Errorf("duplicate volume: %s", name)
	}
	if cfg.Volumes == nil {
		cfg.Volumes = make(map[string]struct{})
	}
	cfg.Volumes[name] = struct{}{}
	return nil
}
