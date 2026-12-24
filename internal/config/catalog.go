package config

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

func GetFrameworks(language string) []string {
	return slices.Clone(supportedFrameworks[language])
}

func IsFrameworkSupported(language string, framework string) bool {
	return slices.Contains(GetFrameworks(language), framework)
}
