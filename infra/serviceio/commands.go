package serviceio

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/kevintherm/devkit/core/domain"
)

// commands runs a plan's preparation commands from DEVKIT_HOME, with HOME and
// TMPDIR there too, so they cannot drop files elsewhere by accident.
func (f Files) commands(ctx context.Context, commands []domain.Command) error {
	for _, command := range commands {
		if !filepath.IsAbs(command.Bin) {
			return fmt.Errorf("prepare command needs an absolute binary: %q", command.Bin)
		}
		run, cancel := context.WithTimeout(ctx, 30*time.Second)
		cmd := exec.CommandContext(run, command.Bin, command.Args...)
		cmd.Dir = f.Layout.Root
		cmd.Env = append(cmd.Environ(), "HOME="+f.Layout.Root, "TMPDIR="+f.Layout.Root)
		output, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			return fmt.Errorf("%s %s: %w: %s", filepath.Base(command.Bin), strings.Join(command.Args, " "), err,
				strings.TrimSpace(string(output)))
		}
	}
	return nil
}
