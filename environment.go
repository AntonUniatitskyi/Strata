package main

import (
	"os"
	"runtime"
)

type ToolInfo struct {
	Name      string
	Path      string
	Version   string
	Available bool
}

type EnvironmentInfo struct {
	OS         string
	Arch       string
	IsNixOS    bool
	HasNix     bool
	InNixShell bool
	Tools      map[string]ToolInfo
}

func isNixOS() bool {
	if runtime.GOOS != "linux" {
		return false
	}

	_, err := os.Stat("/etc/NIXOS")
	return err == nil
}

func hasNix() bool {
	return commandExists("nix-shell")
}

func inNixShell() bool {
	return os.Getenv("IN_NIX_SHELL") != ""
}

func detectTool(name string, candidates []string, versionArgs ...string) ToolInfo {
	tool := ToolInfo{Name: name}

	path, err := findCommand(candidates...)
	if err != nil {
		return tool
	}
	tool.Path = path
	tool.Available = true

	if len(versionArgs) > 0 {
		if version, err := captureCommand(".", path, versionArgs...); err == nil {
			tool.Version = version
		}
	}
	return tool
}

func DetectEnvironment() EnvironmentInfo {
	env := EnvironmentInfo{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		IsNixOS:    isNixOS(),
		HasNix:     hasNix(),
		InNixShell: inNixShell(),
		Tools:      make(map[string]ToolInfo),
	}

	env.Tools["python"] = detectTool("python", []string{"python3", "python"}, "--version")
	env.Tools["node"] = detectTool("node", []string{"node"}, "--version")
	env.Tools["pnpm"] = detectTool("pnpm", []string{"pnpm"}, "--version")
	env.Tools["npm"] = detectTool("npm", []string{"npm"}, "--version")
	env.Tools["go"] = detectTool("go", []string{"go"}, "version")
	env.Tools["docker"] = detectTool("docker", []string{"docker"}, "--version")
	env.Tools["git"] = detectTool("git", []string{"git"}, "--version")
	env.Tools["nix-shell"] = detectTool("nix-shell", []string{"nix-shell"}, "--version")

	return env
}
