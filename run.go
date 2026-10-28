package gopasswall

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type run struct{}

func (r *run) QueryContext(ctx context.Context, command string, arguments []string) (string, error) {
	var stdout, stderr bytes.Buffer

	c := exec.CommandContext(ctx, command, arguments...)
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		return "", fmt.Errorf("%s", strings.TrimSpace(stderr.String()))
	}

	return stdout.String(), nil
}
