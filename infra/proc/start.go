package proc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/state"
)

func (r Runner) Start(ctx context.Context, spec domain.ProcessSpec) (domain.Status, error) {
	result := domain.Status{Instance: spec.ID, State: "stopped"}
	if !filepath.IsAbs(spec.Bin) || !r.validMarker(spec.Marker) ||
		!slices.ContainsFunc(spec.Args, func(arg string) bool {
			return arg == spec.Marker || strings.HasSuffix(arg, "="+spec.Marker)
		}) {
		return result, fmt.Errorf("start %s requires an absolute binary and a envkit state path in its arguments", spec.ID)
	}
	dir, err := r.open(ctx, spec.ID, true)
	if err != nil {
		return result, err
	}
	defer dir.Close()
	name := filepath.Base(r.Paths.PidFile(string(spec.ID)))
	lock, err := state.Lock(ctx, dir, name+".lock")
	if err != nil {
		return result, err
	}
	defer lock.Close()
	current, err := readRecord(dir, name)
	if err == nil {
		running, verifyErr := r.verify(ctx, current)
		if verifyErr != nil {
			return result, verifyErr
		}
		if running {
			return result, fmt.Errorf("%s already running as PID %d", spec.ID, current.PID)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return result, err
	}
	if spec.Elevation != nil {
		return r.startElevated(ctx, dir, name, spec)
	}
	log, err := r.openLog(ctx, spec.ID)
	if err != nil {
		return result, err
	}
	defer log.Close()

	// The caller's deadline bounds startup. A detached service has its own lifecycle.
	cmd := exec.CommandContext(ctx, spec.Bin, spec.Args...)
	cmd.Cancel = nil
	cmd.Dir = r.Paths.Root
	if len(spec.Env) != 0 {
		cmd.Env = cmd.Environ()
		for key, value := range spec.Env {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		return result, fmt.Errorf("start %s: %w", spec.ID, err)
	}
	// Keep the child unreaped until the ownership check, so its PID can't be reused.
	defer func() { go func() { _ = cmd.Wait() }() }()
	startCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	snap, err := awaitMarker(startCtx, cmd.Process.Pid, spec.Marker, inspect)
	if err != nil {
		return result, fmt.Errorf("start %s: %w", spec.ID, err)
	}
	return r.save(startCtx, dir, name, spec.ID, record{PID: cmd.Process.Pid, Started: snap.started, Marker: spec.Marker})
}

func awaitMarker(ctx context.Context, pid int, marker string, inspect func(context.Context, int) (snapshot, error)) (snapshot, error) {
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	missing := fmt.Errorf("PID %d did not retain the ownership marker", pid)
	for {
		current, err := inspect(ctx, pid)
		if err != nil {
			return snapshot{}, err
		}
		if current.started == "" {
			return snapshot{}, missing
		}
		if hasMarker(current.command, marker) {
			return current, nil
		}
		// Some services briefly clear their arguments while setting the process title.
		select {
		case <-ctx.Done():
			return snapshot{}, missing
		case <-tick.C:
		}
	}
}

// save writes the record of a freshly started process, killing it if the
// record cannot be written: an untracked process could never be stopped.
func (r Runner) save(ctx context.Context, dir *os.Root, name string, id domain.InstanceID, rec record) (domain.Status, error) {
	data, err := json.Marshal(rec)
	if err == nil {
		err = state.Replace(ctx, dir, name, data)
	}
	if err != nil {
		_, stopErr := r.signal(ctx, rec, syscall.SIGKILL)
		return domain.Status{Instance: id, State: "stopped"}, errors.Join(err, stopErr)
	}
	return domain.Status{Instance: id, PID: rec.PID, State: "running"}, nil
}

func (r Runner) openLog(ctx context.Context, id domain.InstanceID) (*os.File, error) {
	root, err := r.Paths.Open(ctx, false)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	directory := filepath.Base(r.Paths.Logs())
	if err := root.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}
	name := filepath.Join(directory, filepath.Base(r.Paths.LogFile(string(id))))
	f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err == nil && info.Mode().IsRegular() && info.Sys().(*syscall.Stat_t).Nlink == 1 {
		return f, nil
	}
	f.Close()
	return nil, fmt.Errorf("unsafe service log %s: %v", name, err)
}
