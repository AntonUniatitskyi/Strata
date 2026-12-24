package main

import (
	"fmt"
	"strata/internal/provider"
)

type FastAPIProvider struct{}

var _ provider.Provider = FastAPIProvider{}

func (p FastAPIProvider) Name() string {
	return "fastapi"
}

func (p FastAPIProvider) Language() string {
	return "python"
}

func (p FastAPIProvider) Generate(ctx *provider.GenerationContext) error {
	fmt.Printf("Generating %s project (%s)...\n", p.Name(), p.Language())
	fmt.Printf("Name: %s\n", ctx.Config.Name)
	fmt.Printf("Path: %s\n", ctx.ProjectPath)
	fmt.Printf("Port: %d\n", ctx.Config.Port)
	return nil
}
