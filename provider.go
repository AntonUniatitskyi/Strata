package main

import (
	"fmt"
	"path/filepath"
)

type GenerationContext struct {
	Config      ProjectConfig
	Environment EnvironmentInfo
	ProjectPath string
	Secrets     ProjectSecrets
}

type Provider interface {
	Name() string
	Language() string
	Generate(ctx *GenerationContext) error
}

type ProviderRegistry struct {
	providers map[string]Provider
}

func providerKey(language, framework string) string {
	return language + "/" + framework
}

func NewProviderRegistry() *ProviderRegistry {
	return &ProviderRegistry{providers: make(map[string]Provider)}
}

func (r *ProviderRegistry) Register(p Provider) error {
	key := providerKey(p.Language(), p.Name())
	if _, ok := r.providers[key]; ok {
		return fmt.Errorf("provider %s is already registered", key)
	}
	r.providers[key] = p
	return nil
}

func (r *ProviderRegistry) Get(language, framework string) (Provider, error) {
	key := providerKey(language, framework)
	if provider, ok := r.providers[key]; ok {
		return provider, nil
	}
	return nil, fmt.Errorf("provider %s not found", key)
}

func (ctx *GenerationContext) BackendPath() string {
	switch ctx.Config.Mode {
	case ModeBackend:
		return ctx.ProjectPath
	case ModeFullstack:
		return filepath.Join(ctx.ProjectPath, "backend")
	default:
		return ""
	}
}

func (ctx *GenerationContext) FrontendPath() string {
	switch ctx.Config.Mode {
	case ModeFrontend:
		return ctx.ProjectPath
	case ModeFullstack:
		return filepath.Join(ctx.ProjectPath, "frontend")
	default:
		return ""
	}
}
