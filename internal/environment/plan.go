package environment

import (
	"fmt"
	"slices"
	"strata/internal/config"
	"strata/internal/infrastructure/nix"
)

type EnvironmentPlan struct {
	ToolSources map[string]config.ToolSource
	NixPackages []string
	UseDirenv   bool
}

func (p EnvironmentPlan) RequiresNix() bool {
	for _, source := range p.ToolSources {
		if source == config.SourceNix {
			return true
		}
	}
	return len(p.NixPackages) > 0
}

func BuildPlan(cfg config.ProjectConfig, env Info) (EnvironmentPlan, error) {
	plan := EnvironmentPlan{
		ToolSources: make(map[string]config.ToolSource),
		UseDirenv:   cfg.Environment.UseDirenv,
	}
	tools := RequiredTools(cfg)
	for _, name := range tools {
		source := cfg.Environment.GetToolSource(name)

		resolved, err := ResolveToolSource(name, source, env)
		if err != nil {
			return EnvironmentPlan{}, err
		}
		plan.ToolSources[name] = resolved

		if resolved == config.SourceNix {
			packName, err := nix.PackageForTool(name)
			if err != nil {
				return EnvironmentPlan{}, fmt.Errorf(
					"failed to resolve nix package for tool %q: %w", name, err,
				)
			}
			if !slices.Contains(plan.NixPackages, packName) {
				plan.NixPackages = append(plan.NixPackages, packName)
			}
		}
	}
	for _, pkg := range cfg.Environment.NixPackages {
		if !slices.Contains(plan.NixPackages, pkg) {
			plan.NixPackages = append(plan.NixPackages, pkg)
		}
	}
	for _, pkg := range plan.NixPackages {
		if err := nix.ValidatePackageName(pkg); err != nil {
			return EnvironmentPlan{}, err
		}
	}
	if plan.RequiresNix() && !env.HasNix {
		return EnvironmentPlan{}, fmt.Errorf(
			"environment plan requires nix, but nix is not available",
		)
	}
	if plan.UseDirenv && !plan.RequiresNix() {
		return EnvironmentPlan{}, fmt.Errorf(
			"direnv integration requires a nix environment",
		)
	}
	return plan, nil
}
