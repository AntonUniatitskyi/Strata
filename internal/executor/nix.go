package executor

import "path/filepath"

func buildNixArgs(
	shellPath string,
	name string,
	args ...string,
) ([]string, error) {
	fullPath, err := filepath.Abs(shellPath)
	if err != nil {
		return nil, err
	}

	command := buildShellCommand(name, args...)
	return []string{fullPath, "--run", command}, nil
}

func RunNixCommand(
	workDir string,
	shellPath string,
	name string,
	args ...string,
) error {
	nixArgs, err := buildNixArgs(shellPath, name, args...)
	if err != nil {
		return err
	}

	return RunCommand(workDir, "nix-shell", nixArgs...)
}

func CaptureNixStdout(
	workDir string,
	shellPath string,
	name string,
	args ...string,
) (string, error) {
	nixArgs, err := buildNixArgs(shellPath, name, args...)
	if err != nil {
		return "", err
	}

	return CaptureStdout(workDir, "nix-shell", nixArgs...)
}
