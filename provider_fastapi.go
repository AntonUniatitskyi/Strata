package main

import "fmt"

type FastAPIProvider struct{}

var _ Provider = FastAPIProvider{}

func (p FastAPIProvider) Name() string {
	return "fastapi"
}

func (p FastAPIProvider) Language() string {
	return "python"
}

func (p FastAPIProvider) Generate(ctx *GenerationContext) error {
	fmt.Printf("Generating %s project (%s)...\n", p.Name(), p.Language())
	fmt.Printf("Name: %s\n", ctx.Config.Name)
	fmt.Printf("Path: %s\n", ctx.ProjectPath)
	fmt.Printf("Port: %d\n", ctx.Config.Port)
	return nil
}
