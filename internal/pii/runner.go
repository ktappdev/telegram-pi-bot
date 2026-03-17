package pii

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Runner struct {
	path    string
	args    []string
	timeout time.Duration
}

func NewRunner(path string, args []string, timeout time.Duration) *Runner {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Runner{path: path, args: args, timeout: timeout}
}

func (r *Runner) Run(parent context.Context, message string) (string, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return "", fmt.Errorf("message is required")
	}

	ctx, cancel := context.WithTimeout(parent, r.timeout)
	defer cancel()

	// Build command: pi [args...] "message"
	allArgs := append(r.args, message)
	cmd := exec.CommandContext(ctx, r.path, allArgs...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("pii command timed out after %s", r.timeout)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("pii command failed: %s", msg)
	}

	result := strings.TrimSpace(stdout.String())
	if result == "" {
		return "", fmt.Errorf("pii command returned no output")
	}

	return result, nil
}
