package fastapi

import (
	"fmt"
	"strata/internal/provider"
)

type Provider struct{}

var _ provider.Provider = Provider{}

func (p Provider) Name() string {
	return "fastapi"
}

func (p Provider) Language() string {
	return "python"
}

func (p Provider) Generate(ctx *provider.GenerationContext) error {
	fmt.Printf("Generating %s project (%s)...\n", p.Name(), p.Language())
	fmt.Printf("Name: %s\n", ctx.Config.Name)
	fmt.Printf("Path: %s\n", ctx.ProjectPath)
	fmt.Printf("Port: %d\n", ctx.Config.Port)
	return nil
}
