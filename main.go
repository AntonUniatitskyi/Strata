package main

import (
	"fmt"
)

func main() {
	env := DetectEnvironment()

	fmt.Printf("OS: %s\n", env.OS)
	fmt.Printf("Architecture: %s\n", env.Arch)
	fmt.Printf("NixOS: %t\n", env.IsNixOS)
	fmt.Printf("Has Nix: %t\n", env.HasNix)
	fmt.Printf("In Nix Shell: %t\n", env.InNixShell)

	fmt.Println("\nDetected tools:")

	for name, tool := range env.Tools {
		fmt.Printf("\n%s:\n", name)
		fmt.Printf("  Available: %t\n", tool.Available)
		fmt.Printf("  Path: %s\n", tool.Path)
		fmt.Printf("  Version: %s\n", tool.Version)
	}

	fmt.Println("\n--- Project generation ---")

	cfg := ProjectConfig{
		Name:      "strata-demo",
		Language:  "python",
		Framework: "fastapi",
		Port:      8000,
		Docker:    true,
		NixOS:     true,
	}

	if err := Generate(cfg); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
}
