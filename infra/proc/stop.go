package proc

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"syscall"
	"time"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/state"
)

func (r Runner) Stop(ctx context.Context, id domain.InstanceID, signal domain.Signal) error {
	var sig syscall.Signal
	switch signal {
	case domain.Terminate:
		sig = syscall.SIGTERM
	case domain.Interrupt:
		sig = syscall.SIGINT
	case domain.Quit:
		sig = syscall.SIGQUIT
	default:
		return fmt.Errorf("invalid stop signal %q", signal)
	}
	dir, err := r.open(ctx, id, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer dir.Close()
	name := filepath.Base(r.Paths.PidFile(string(id)))
	lock, err := state.Lock(ctx, dir, name+".lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	rec, err := readRecord(dir, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	running, err := r.signal(ctx, rec, sig)
	if err != nil {
		return err
	}
	if running {
		running, err = r.wait(ctx, rec, domain.StopTimeout)
		if err != nil {
			return err
		}
	}
	if running {
		running, err = r.signal(ctx, rec, syscall.SIGKILL)
		if err != nil {
			return err
		}
		if running {
			running, err = r.wait(ctx, rec, 2*time.Second)
			if err != nil {
				return err
			}
		}
	}
	if running {
		return fmt.Errorf("PID %d still running after SIGKILL", rec.PID)
	}
	return dir.Remove(name)
}

func (r Runner) signal(ctx context.Context, rec record, sig syscall.Signal) (bool, error) {
	running, err := r.verify(ctx, rec)
	if err != nil || !running {
		return running, err
	}
	if err := ctx.Err(); err != nil {
		return true, err
	}
	if rec.Elevated {
		if err = r.killElevated(ctx, rec, sig); err != nil {
			// kill exits non-zero for a process that already ended.
			if running, verifyErr := r.verify(ctx, rec); verifyErr == nil && !running {
				return false, nil
			}
		}
	} else {
		err = syscall.Kill(rec.PID, sig)
	}
	if errors.Is(err, syscall.ESRCH) {
		return r.verify(ctx, rec)
	}
	return true, err
}

func (r Runner) wait(ctx context.Context, rec record, timeout time.Duration) (bool, error) {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		// A stopping service can replace its command title. Ownership is
		// checked again if another signal is required.
		current, err := inspect(ctx, rec.PID)
		if err != nil || current.started != rec.Started {
			return false, err
		}
		select {
		case <-ctx.Done():
			return true, ctx.Err()
		case <-deadline.C:
			return true, nil
		case <-tick.C:
		}
	}
}
