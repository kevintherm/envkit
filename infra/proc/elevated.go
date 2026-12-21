package proc

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kevintherm/envkit/core/domain"
)

// startElevated runs a self-daemonizing binary through sudo, then adopts the
// PID it writes, after the same ownership checks as any other process.
func (r Runner) startElevated(ctx context.Context, dir *os.Root, name string, spec domain.ProcessSpec) (domain.Status, error) {
	result := domain.Status{Instance: spec.ID, State: "stopped"}
	pidFile := spec.Elevation.PIDFile
	if r.Elevate == nil {
		return result, fmt.Errorf("start %s: no sudo adapter", spec.ID)
	}
	if filepath.Dir(pidFile) != filepath.Clean(r.Paths.Run()) || !r.validMarker(pidFile) {
		return result, fmt.Errorf("start %s: elevated PID file must be in %s", spec.ID, r.Paths.Run())
	}
	if len(spec.Env) != 0 {
		return result, fmt.Errorf("start %s: sudo does not pass environment variables", spec.ID)
	}
	base := filepath.Base(pidFile)
	if err := dir.Remove(base); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return result, err
	}
	if err := r.Elevate(ctx, spec.Elevation.Reason, append([]string{spec.Bin}, spec.Args...)...); err != nil {
		return result, fmt.Errorf("start %s: %w", spec.ID, err)
	}
	startCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	pid, err := waitPID(startCtx, dir, base)
	if err != nil {
		return result, fmt.Errorf("start %s: %w", spec.ID, err)
	}
	snap, err := inspect(startCtx, pid)
	if err != nil {
		return result, err
	}
	if snap.started == "" || !hasMarker(snap.command, spec.Marker) {
		return result, fmt.Errorf("start %s: PID %d from %s is not the service envkit started", spec.ID, pid, pidFile)
	}
	return r.save(startCtx, dir, name, spec.ID, record{PID: pid, Started: snap.started, Marker: spec.Marker, Elevated: true})
}

func waitPID(ctx context.Context, dir *os.Root, name string) (int, error) {
	for {
		data, err := dir.ReadFile(name)
		if err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil && pid > 1 {
				return pid, nil
			}
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("no PID written to %s", name)
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// killElevated signals a root process through sudo. The caller has already
// verified that the PID still runs the command envkit started.
func (r Runner) killElevated(ctx context.Context, rec record, sig syscall.Signal) error {
	if r.Elevate == nil {
		return fmt.Errorf("PID %d runs as root and no sudo adapter is set", rec.PID)
	}
	reason := fmt.Sprintf("envkit needs sudo to signal PID %d, which it started as root.", rec.PID)
	return r.Elevate(ctx, reason, "/bin/kill", "-"+strconv.Itoa(int(sig)), strconv.Itoa(rec.PID))
}
