// Package projectrun runs a project's argument vector under its selected toolchains.
package projectrun

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/portprobe"
	"github.com/kevintherm/envkit/infra/proc"
)

type Runner struct{ Paths paths.Layout }

func (r Runner) Run(ctx context.Context, p domain.Project, runtimes []usecase.RuntimeEnvironment, probe bool, out io.Writer) error {
	if err := p.Validate(); err != nil {
		return err
	}
	if err := (paths.Layout{Root: p.Directory}).Validate(); err != nil {
		return err
	}
	if err := r.Paths.Validate(); err != nil {
		return err
	}
	if probe {
		for _, port := range p.Ports {
			if err := (portprobe.Probe{}).Check(ctx, domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: port}); err != nil {
				return err
			}
		}
	}
	env := os.Environ()
	if p.EnvFile != "" {
		name := p.EnvFile
		if !filepath.IsAbs(name) {
			name = filepath.Join(p.Directory, name)
		}
		variables, err := readEnv(ctx, name)
		if err != nil {
			return err
		}
		env = append(env, variables...)
	}
	var dirs []string
	for _, runtime := range runtimes {
		dirs = append(dirs, runtime.BinDir)
		for key, value := range runtime.Vars {
			env = append(env, key+"="+value)
		}
	}
	for i := len(env) - 1; i >= 0; i-- {
		if value, ok := strings.CutPrefix(env[i], "PATH="); ok {
			dirs = append(dirs, filepath.SplitList(value)...)
			break
		}
	}
	env = append(env, "PATH="+strings.Join(dirs, string(os.PathListSeparator)))
	if len(p.Ports) > 0 {
		port := strconv.Itoa(int(p.Ports[0]))
		env = append(env, "HOST=127.0.0.1", "PORT="+port, "ADDR="+net.JoinHostPort("127.0.0.1", port))
	}
	bin, err := executable(p.Command[0], p.Directory, dirs)
	if err != nil {
		return err
	}
	marker := r.Paths.Server(string(p.Instance()))
	return (proc.Runner{Paths: r.Paths}).Foreground(ctx, marker, p.Directory, bin, p.Command[1:], env, out)
}

func executable(name, dir string, paths []string) (string, error) {
	if strings.ContainsRune(name, '/') {
		if !filepath.IsAbs(name) {
			name = filepath.Join(dir, name)
		}
		return name, nil
	}
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			continue
		}
		candidate := filepath.Join(path, name)
		info, err := os.Stat(candidate)
		if err == nil && info.Mode().IsRegular() && info.Mode()&0111 != 0 {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("project command %q was not found on PATH", name)
}
