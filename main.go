package main

import (
	"fmt"
)

func main() {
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
