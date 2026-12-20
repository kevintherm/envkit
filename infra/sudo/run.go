package sudo

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

type nonInteractiveKey struct{}

// NonInteractive marks ctx as coming from a caller without a terminal, such as
// the MCP server. Run then uses cached sudo credentials or fails; it never
// prompts, and it keeps stdout free for the caller's protocol.
func NonInteractive(ctx context.Context) context.Context {
	return context.WithValue(ctx, nonInteractiveKey{}, true)
}

func Run(ctx context.Context, reason string, input io.Reader, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	fmt.Fprintln(os.Stderr, reason)
	if os.Geteuid() == 0 {
		return run(ctx, input, os.Stdout, args[0], args[1:]...)
	}
	if ctx.Value(nonInteractiveKey{}) != nil {
		if err := run(ctx, input, os.Stderr, "/usr/bin/sudo", append([]string{"-n", "--"}, args...)...); err != nil {
			// sudo caches credentials per terminal, so a `sudo -v` elsewhere doesn't help here.
			return fmt.Errorf("%s It can't ask for a password here: run the same devkit command in a terminal (%w)",
				strings.TrimSpace(reason), err)
		}
		return nil
	}
	if err := run(ctx, os.Stdin, os.Stdout, "/usr/bin/sudo", "-v"); err != nil {
		return fmt.Errorf("authenticate sudo: %w", err)
	}
	return run(ctx, input, os.Stdout, "/usr/bin/sudo", append([]string{"-n", "--"}, args...)...)
}

func run(ctx context.Context, input io.Reader, out io.Writer, bin string, args ...string) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = input, out, os.Stderr
	return cmd.Run()
}
