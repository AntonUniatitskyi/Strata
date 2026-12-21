package main

import "fmt"

type DjangoProvider struct{}

var _ Provider = DjangoProvider{}

func (p DjangoProvider) Name() string {
	return "django"
}

func (p DjangoProvider) Language() string {
	return "python"
}

func (p DjangoProvider) Generate(ctx *GenerationContext) error {
	fmt.Printf("Generating %s project (%s)...\n", p.Name(), p.Language())
	fmt.Printf("Name: %s\n", ctx.Config.Name)
	fmt.Printf("Path: %s\n", ctx.ProjectPath)
	fmt.Printf("Port: %d\n", ctx.Config.Port)
	return nil
}
