package server

import (
	"bytes"
	"os/exec"
	"strings"
)

func runGoEnvGOROOT() (string, error) {
	cmd := exec.Command("go", "env", "GOROOT")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.String()), nil
}
