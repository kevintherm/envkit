package dev

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func (s session) watch(ctx context.Context, goBin string) (result error) {
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	var last, lastScanError string
	var running <-chan error
	var stop context.CancelFunc
	stopBackend := func() error {
		if running == nil {
			return nil
		}
		stop()
		err := <-running
		running = nil
		return withoutCancellation(err)
	}
	defer func() { result = errors.Join(result, stopBackend()) }()
	for ctx.Err() == nil {
		snapshot, err := sourceSnapshot(ctx, s.project.Backend, s.group.Paths.Root, s.project.Frontend)
		switch {
		case ctx.Err() != nil:
			return nil
		case err != nil:
			if message := err.Error(); message != lastScanError {
				fmt.Fprintf(s.output, "[go] Watch failed: %s\n", message)
				lastScanError = message
			}
		case snapshot != last || lastScanError != "":
			last, lastScanError = snapshot, ""
			binary, err := s.build(ctx, goBin)
			if ctx.Err() != nil {
				return nil
			}
			if err != nil {
				fmt.Fprintf(s.output, "[go] Build failed: %v. Waiting for another edit.\n", err)
				break
			}
			if err := stopBackend(); err != nil {
				fmt.Fprintf(s.output, "[go] Previous process exited: %v\n", err)
			}
			if err := checkPort(ctx, s.project.BackendPort); err != nil {
				fmt.Fprintf(s.output, "[go] %v. Waiting for another edit.\n", err)
				break
			}
			runCtx, cancelRun := context.WithCancel(ctx)
			stop = cancelRun
			done := make(chan error, 1)
			running = done
			fmt.Fprintln(s.output, "[go] Starting the rebuilt backend")
			go func() {
				done <- s.group.Foreground(runCtx, s.dir, s.project.Backend, binary, nil, backendEnv(s.project.BackendPort), s.output)
			}()
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		case err := <-running:
			stop()
			running = nil
			if ctx.Err() == nil {
				fmt.Fprintf(s.output, "[go] Backend exited (%v). Waiting for another edit.\n", err)
			}
		}
	}
	return nil
}

func (s session) build(ctx context.Context, goBin string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	output := filepath.Join(s.dir, "backend.next")
	binary := filepath.Join(s.dir, "backend")
	fmt.Fprintln(s.output, "[go] Building", s.project.Package)
	args := []string{"build", "-o", output, s.project.Package}
	if err := s.group.Foreground(ctx, s.dir, s.project.Backend, goBin, args, os.Environ(), s.output); err != nil {
		return "", err
	}
	return binary, os.Rename(output, binary)
}

// sourceSnapshot fingerprints the Go inputs under dir. It skips envkit state,
// the frontend tree, VCS data, dependencies and dot directories.
func sourceSnapshot(ctx context.Context, dir string, skip ...string) (string, error) {
	hash := sha256.New()
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			name := entry.Name()
			if path != dir && (slices.Contains(skip, path) || name == "node_modules" || name == "vendor" || strings.HasPrefix(name, ".")) {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() && goInput(entry.Name()) {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			fmt.Fprintf(hash, "%q %d %d\n", path, info.Size(), info.ModTime().UnixNano())
		}
		return nil
	})
	return string(hash.Sum(nil)), err
}

func goInput(name string) bool {
	return strings.HasSuffix(name, ".go") || name == "go.mod" || name == "go.sum" || name == "go.work" || name == ".env"
}
