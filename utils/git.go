package utils

import (
	"bytes"
	"fmt"
	"os/exec"
)

func RunGitCommand(args ...string) (string, error) {
	cmd := exec.Command("git", args...)

	var out bytes.Buffer
	var stderr bytes.Buffer

	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()

	if err != nil {
		return "", fmt.Errorf("git command error : %v\n%s", err, stderr.String())
	}

	return out.String(), nil
}
