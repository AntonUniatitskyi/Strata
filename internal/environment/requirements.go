package environment

import "strata/internal/config"

func RequiredTools(cfg config.ProjectConfig) []string {
	var tools []string

	switch cfg.Language {
	case "python":
		tools = append(tools, "python")
	case "go":
		tools = append(tools, "go")
	}

	if cfg.Docker {
		tools = append(tools, "docker")
	}

	return tools
}
