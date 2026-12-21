// Package dev runs a foreground Go and Vite session.
package dev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/portprobe"
	"github.com/kevintherm/envkit/infra/proc"
)

const loopback = "127.0.0.1"

type Runner struct{ Paths paths.Layout }

type session struct {
	project domain.DevProject
	group   proc.Runner
	dir     string
	output  io.Writer
}

func (r Runner) Run(ctx context.Context, site domain.Site, output io.Writer) error {
	if site.Dev == nil {
		return fmt.Errorf("%s is not a development site", site.Domain)
	}
	if err := site.Validate(); err != nil {
		return err
	}
	p := *site.Dev
	for _, dir := range []string{p.Frontend, p.Backend} {
		if err := (paths.Layout{Root: dir}).Validate(); err != nil {
			return err
		}
		info, err := os.Stat(dir)
		if err != nil {
			return fmt.Errorf("development directory: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s must be a directory", dir)
		}
	}
	if _, err := os.Stat(filepath.Join(p.Frontend, "package.json")); err != nil {
		return fmt.Errorf("frontend needs a package.json: %w", err)
	}
	goBin, err := executable("go")
	if err != nil {
		return err
	}
	npm, err := executable("npm")
	if err != nil {
		return err
	}
	for _, port := range p.Ports() {
		if err := checkPort(ctx, port); err != nil {
			return err
		}
	}
	root, err := r.Paths.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	devRun, err := filepath.Rel(r.Paths.Root, r.Paths.DevRun())
	if err != nil {
		return err
	}
	if err := root.MkdirAll(devRun, 0700); err != nil {
		return err
	}
	dir, err := os.MkdirTemp(r.Paths.DevRun(), "session-")
	if err != nil {
		return err
	}
	defer root.RemoveAll(filepath.Join(devRun, filepath.Base(dir)))
	s := session{project: p, group: proc.Runner{Paths: r.Paths}, dir: dir, output: &lockedWriter{out: output}}
	return s.run(ctx, site.Domain, npm, goBin)
}

func (s session) run(ctx context.Context, hostname, npm, goBin string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	frontend := make(chan error, 1)
	backend := make(chan error, 1)
	fmt.Fprintf(s.output, "Development site https://%s/\n", hostname)
	go func() {
		port := strconv.Itoa(int(s.project.FrontendPort))
		env := append(os.Environ(), "__VITE_ADDITIONAL_SERVER_ALLOWED_HOSTS="+hostname)
		args := []string{"run", "dev", "--", "--host", loopback, "--port", port, "--strictPort"}
		frontend <- s.group.Foreground(ctx, s.dir, s.project.Frontend, npm, args, env, s.output)
	}()
	go func() { backend <- s.watch(ctx, goBin) }()
	select {
	case err := <-frontend:
		if ctx.Err() == nil && err == nil {
			err = errors.New("npm run dev exited")
		} else if err != nil && !errors.Is(err, context.Canceled) {
			err = fmt.Errorf("npm run dev: %w", err)
		}
		cancel()
		return errors.Join(withoutCancellation(err), withoutCancellation(<-backend))
	case err := <-backend:
		cancel()
		return errors.Join(withoutCancellation(err), withoutCancellation(<-frontend))
	}
}

func executable(name string) (string, error) {
	bin, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("development workflow needs %s on PATH: %w", name, err)
	}
	return filepath.Abs(bin)
}

func checkPort(ctx context.Context, port uint16) error {
	return (portprobe.Probe{}).Check(ctx, domain.PortSpec{Network: "tcp4", Host: loopback, Port: port})
}

func backendEnv(port uint16) []string {
	value := strconv.Itoa(int(port))
	return append(os.Environ(), "HOST="+loopback, "PORT="+value, "ADDR="+net.JoinHostPort(loopback, value))
}

func withoutCancellation(err error) error {
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

type lockedWriter struct {
	mu  sync.Mutex
	out io.Writer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.out.Write(p)
}
