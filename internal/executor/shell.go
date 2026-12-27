package executor

import "strings"

func shellQuote(value string) string {
	escaped := strings.ReplaceAll(value, "'", `'\''`)
	return "'" + escaped + "'"
}

func buildShellCommand(name string, args ...string) string {
	parts := []string{shellQuote(name)}

	for _, arg := range args {
		parts = append(parts, shellQuote(arg))
	}

	return strings.Join(parts, " ")
}
