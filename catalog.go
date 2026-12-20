package main

import "slices"

var supportedAddons = []string{
	"postgres",
	"redis",
	"mongodb",
}

var supportedFrameworks = map[string][]string{
	"python": {"django", "fastapi", "flask"},
	"go":     {"chi", "gin"},
}

func getFrameworks(language string) []string {
	return slices.Clone(supportedFrameworks[language])
}

func isFrameworkSupported(language string, framework string) bool {
	return slices.Contains(getFrameworks(language), framework)
}
