package proc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// Foreground runs a tool in a private session, so its script subprocesses can
// be stopped together even when the tool rewrites its process title.
func (r Runner) Foreground(ctx context.Context, marker, dir, bin string, args, env []string, output io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	result, report, err := os.Pipe()
	if err != nil {
		return err
	}
	defer result.Close()
	defer report.Close()
	cmd := exec.CommandContext(context.WithoutCancel(ctx), self, append([]string{"dev-process-worker", marker, bin}, args...)...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdout, cmd.Stderr = output, output
	cmd.ExtraFiles = []*os.File{report}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.WaitDelay = 2 * time.Second
	control, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer control.Close()
	if err := cmd.Start(); err != nil {
		return err
	}
	report.Close()
	var once sync.Once
	stop := context.AfterFunc(ctx, func() { once.Do(func() { control.Close() }) })
	defer stop()
	waitErr := cmd.Wait()
	var message string
	if err := json.NewDecoder(result).Decode(&message); err != nil {
		return fmt.Errorf("development process supervisor: %w", errors.Join(waitErr, err))
	}
	if message != "" {
		return errors.New(message)
	}
	return ctx.Err()
}

// ForegroundWorker is called only in the session leader created by Foreground.
func (r Runner) ForegroundWorker(ctx context.Context, marker, bin string, args []string) error {
	ctx = context.WithoutCancel(ctx)
	pid := os.Getpid()
	if syscall.Getpgrp() != pid {
		return fmt.Errorf("development process supervisor needs a private process group")
	}
	current, err := inspect(ctx, pid)
	if err != nil {
		return err
	}
	identity := record{PID: pid, Started: current.started, Marker: marker}
	signalGroup := func(signal syscall.Signal) error {
		owned, err := r.verify(ctx, identity)
		if err != nil {
			return err
		}
		if !owned {
			return fmt.Errorf("cannot verify development process group %d", pid)
		}
		return syscall.Kill(-pid, signal)
	}
	if owned, err := r.verify(ctx, identity); !owned {
		return fmt.Errorf("cannot verify development process supervisor: %v", err)
	}
	report := os.NewFile(3, "development process result")
	defer report.Close()
	// The tool must not inherit the parent's reporting pipe.
	syscall.CloseOnExec(3)
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	var toolErr error
	if toolErr = cmd.Start(); toolErr == nil {
		wait := make(chan error, 1)
		go func() { wait <- cmd.Wait() }()
		parentClosed := make(chan struct{})
		go func() {
			_, _ = io.Copy(io.Discard, os.Stdin)
			close(parentClosed)
		}()
		select {
		case toolErr = <-wait:
		case <-parentClosed:
		}
	}
	// On normal completion the group may still contain npm's script children.
	if err := signalGroup(syscall.SIGTERM); err != nil {
		return err
	}
	time.Sleep(250 * time.Millisecond)
	message := ""
	if toolErr != nil {
		message = toolErr.Error()
		if len(message) > 1024 {
			message = message[:1024]
		}
	}
	if err := json.NewEncoder(report).Encode(message); err != nil {
		return errors.Join(err, signalGroup(syscall.SIGKILL))
	}
	return signalGroup(syscall.SIGKILL)
}
