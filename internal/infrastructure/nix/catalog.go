package nix

import "fmt"

var toolPackages = map[string]string{
	"python": "python3",
	"node":   "nodejs_22",
	"pnpm":   "pnpm",
	"npm":    "nodejs_22",
	"go":     "go",
	"git":    "git",
}

func PackageForTool(name string) (string, error) {
	pkg, ok := toolPackages[name]
	if !ok {
		return "", fmt.Errorf("unknown tool %q", name)
	}
	return pkg, nil
}
