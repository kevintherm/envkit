package proc

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kevintherm/devkit/core/domain"
)

type snapshot struct {
	started, command string
}

func inspect(ctx context.Context, pid int) (snapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/ps", "-ww", "-p", strconv.Itoa(pid), "-o", "stat=", "-o", "lstart=", "-o", "command=")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 && len(output) == 0 && len(exit.Stderr) == 0 {
			if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
				return snapshot{}, nil
			}
		}
		return snapshot{}, fmt.Errorf("inspect PID %d: %w", pid, err)
	}
	fields := strings.Fields(string(output))
	if len(fields) < 7 {
		return snapshot{}, fmt.Errorf("incomplete process snapshot for PID %d", pid)
	}
	if strings.HasPrefix(fields[0], "Z") {
		return snapshot{}, nil
	}
	return snapshot{started: strings.Join(fields[1:6], " "), command: strings.TrimSpace(string(output))}, nil
}

func (r Runner) validMarker(marker string) bool {
	root, err := filepath.Abs(r.Paths.Root)
	if err != nil || !filepath.IsAbs(marker) || filepath.Clean(marker) != marker {
		return false
	}
	rel, err := filepath.Rel(root, marker)
	return err == nil && rel != "." && filepath.IsLocal(rel)
}

func hasMarker(command, marker string) bool {
	pos := strings.Index(command, marker)
	for pos >= 0 {
		end := pos + len(marker)
		before := pos == 0 || strings.ContainsRune(" =:\"'(", rune(command[pos-1]))
		after := end == len(command) || strings.ContainsRune(" \"')", rune(command[end]))
		if before && after {
			return true
		}
		next := strings.Index(command[end:], marker)
		if next < 0 {
			return false
		}
		pos = end + next
	}
	return false
}

func (r Runner) verify(ctx context.Context, rec record) (bool, error) {
	current, err := inspect(ctx, rec.PID)
	if err != nil || current.started == "" {
		return false, err
	}
	if current.started != rec.Started || !r.validMarker(rec.Marker) || !hasMarker(current.command, rec.Marker) {
		return false, fmt.Errorf("PID %d: %w", rec.PID, domain.ErrNotOwned)
	}
	return true, nil
}
