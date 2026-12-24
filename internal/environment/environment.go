package environment

import (
	"os"
	"runtime"
	"strata/internal/executor"
)

type ToolInfo struct {
	Name      string
	Path      string
	Version   string
	Available bool
}

type Info struct {
	OS         string
	Arch       string
	IsNixOS    bool
	HasNix     bool
	InNixShell bool
	Tools      map[string]ToolInfo
}

func IsNixOS() bool {
	if runtime.GOOS != "linux" {
		return false
	}

	_, err := os.Stat("/etc/NIXOS")
	return err == nil
}

func HasNix() bool {
	return executor.CommandExists("nix-shell")
}

func InNixShell() bool {
	return os.Getenv("IN_NIX_SHELL") != ""
}

func DetectTool(name string, candidates []string, versionArgs ...string) ToolInfo {
	tool := ToolInfo{Name: name}

	path, err := executor.FindCommand(candidates...)
	if err != nil {
		return tool
	}
	tool.Path = path
	tool.Available = true

	if len(versionArgs) > 0 {
		if version, err := executor.CaptureCommand(".", path, versionArgs...); err == nil {
			tool.Version = version
		}
	}
	return tool
}

func DetectEnvironment() Info {
	env := Info{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		IsNixOS:    IsNixOS(),
		HasNix:     HasNix(),
		InNixShell: InNixShell(),
		Tools:      make(map[string]ToolInfo),
	}

	env.Tools["python"] = DetectTool("python", []string{"python3", "python"}, "--version")
	env.Tools["node"] = DetectTool("node", []string{"node"}, "--version")
	env.Tools["pnpm"] = DetectTool("pnpm", []string{"pnpm"}, "--version")
	env.Tools["npm"] = DetectTool("npm", []string{"npm"}, "--version")
	env.Tools["go"] = DetectTool("go", []string{"go"}, "version")
	env.Tools["docker"] = DetectTool("docker", []string{"docker"}, "--version")
	env.Tools["git"] = DetectTool("git", []string{"git"}, "--version")
	env.Tools["nix-shell"] = DetectTool("nix-shell", []string{"nix-shell"}, "--version")

	return env
}
