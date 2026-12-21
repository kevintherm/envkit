// Package command runs external tools for use cases, without a shell.
package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Runner implements boundary.Commands.
type Runner struct{ Env []string }

const (
	outputTimeout = 2 * time.Minute
	// Machine init downloads a VM image and image pulls can be large.
	streamTimeout = 60 * time.Minute
)

func (r Runner) Output(ctx context.Context, bin string, args ...string) ([]byte, error) {
	if !filepath.IsAbs(bin) {
		return nil, fmt.Errorf("command needs an absolute binary: %q", bin)
	}
	ctx, cancel := context.WithTimeout(ctx, outputTimeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, args...)
	if len(r.Env) > 0 {
		cmd.Env = append(os.Environ(), r.Env...)
	}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, failure(bin, err, stderr.Bytes())
	}
	return stdout.Bytes(), nil
}

func (r Runner) Stream(ctx context.Context, out io.Writer, bin string, args ...string) error {
	if !filepath.IsAbs(bin) {
		return fmt.Errorf("command needs an absolute binary: %q", bin)
	}
	ctx, cancel := context.WithTimeout(ctx, streamTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	if len(r.Env) > 0 {
		cmd.Env = append(os.Environ(), r.Env...)
	}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return failure(bin, err, nil)
	}
	return nil
}

func failure(bin string, err error, stderr []byte) error {
	var exit *exec.ExitError
	msg := strings.TrimSpace(string(stderr))
	if len(msg) > 2048 {
		msg = msg[:2048] + "…"
	}
	if errors.As(err, &exit) && msg != "" {
		return fmt.Errorf("%s: %s", filepath.Base(bin), msg)
	}
	return fmt.Errorf("%s: %w", filepath.Base(bin), err)
}
