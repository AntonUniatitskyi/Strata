package provider

import (
	"fmt"
	"path/filepath"
	"strata/internal/config"
	"strata/internal/environment"
	"strata/internal/executor"
	"strata/internal/secrets"
)

type GenerationContext struct {
	Config      config.ProjectConfig
	Environment environment.Info
	ProjectPath string
	Secrets     secrets.Project
	Plan        environment.EnvironmentPlan
}

type Provider interface {
	Name() string
	Language() string
	Generate(ctx *GenerationContext) error
}

type Registry struct {
	providers map[string]Provider
}

func providerKey(language, framework string) string {
	return language + "/" + framework
}

func NewRegistry() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

func (r *Registry) Register(p Provider) error {
	key := providerKey(p.Language(), p.Name())
	if _, ok := r.providers[key]; ok {
		return fmt.Errorf("provider %s is already registered", key)
	}
	r.providers[key] = p
	return nil
}

func (r *Registry) Get(language, framework string) (Provider, error) {
	key := providerKey(language, framework)
	if provider, ok := r.providers[key]; ok {
		return provider, nil
	}
	return nil, fmt.Errorf("provider %s not found", key)
}

func (ctx *GenerationContext) BackendPath() string {
	switch ctx.Config.Mode {
	case config.ModeBackend:
		return ctx.ProjectPath
	case config.ModeFullstack:
		return filepath.Join(ctx.ProjectPath, "backend")
	default:
		return ""
	}
}

func (ctx *GenerationContext) FrontendPath() string {
	switch ctx.Config.Mode {
	case config.ModeFrontend:
		return ctx.ProjectPath
	case config.ModeFullstack:
		return filepath.Join(ctx.ProjectPath, "frontend")
	default:
		return ""
	}
}

func (ctx *GenerationContext) NixShellPath() string {
	return filepath.Join(ctx.ProjectPath, "shell.nix")
}

func (ctx *GenerationContext) RunCommand(
	workDir string,
	name string,
	args ...string,
) error {
	if ctx.Plan.RequiresNix() {
		return executor.RunNixCommand(workDir, ctx.NixShellPath(), name, args...)
	}
	return executor.RunCommand(workDir, name, args...)
}

func (ctx *GenerationContext) CaptureStdout(
	workDir string,
	name string,
	args ...string,
) (string, error) {
	if ctx.Plan.RequiresNix() {
		return executor.CaptureNixStdout(workDir, ctx.NixShellPath(), name, args...)
	}
	return executor.CaptureStdout(workDir, name, args...)
}

func (ctx *GenerationContext) ResolveTool(name string) (string, error) {
	source, ok := ctx.Plan.ToolSources[name]
	if !ok {
		return "", fmt.Errorf("unknown tool %q", name)
	}

	switch source {
	case config.SourceSystem:
		tool, ok := ctx.Environment.Tools[name]
		if !ok || !tool.Available {
			return "", fmt.Errorf("system tool %q is not available", name)
		}
		if tool.Path == "" {
			return "", fmt.Errorf("system tool %q has an empty path", name)
		}
		return filepath.Abs(tool.Path)

	case config.SourceNix:
		if name == "python" {
			return "python3", nil
		}
		return name, nil

	default:
		return "", fmt.Errorf("unsupported tool source %q for tool %q", source, name)
	}
}
