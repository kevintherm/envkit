// Package startup installs explicitly selected development sites as systemd user units.
package startup

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/command"
	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/state"
)

type Systemd struct {
	Paths      paths.Layout
	Executable string
}

func (s Systemd) Configure(ctx context.Context, action string, opts domain.BootOptions, out io.Writer) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("automatic startup uses Linux systemd user services")
	}
	unit, err := bootUnitName(opts.Domain)
	if err != nil {
		return err
	}
	const ctl = "/usr/bin/systemctl"
	if _, err := os.Stat(ctl); err != nil {
		return fmt.Errorf("systemd user manager is required: %w", err)
	}
	path := filepath.Join(s.Paths.Boot(), unit)
	args := []string{"--user", action}
	if opts.Now {
		args = append(args, "--now")
	}
	if action == "disable" {
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("no envkit-managed boot unit for %s: %w", opts.Domain, err)
		}
		return (command.Runner{}).Stream(ctx, out, ctl, append(args, unit)...)
	}
	data, err := s.render(opts)
	if err != nil {
		return err
	}
	root, err := s.Paths.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	base := filepath.Base(s.Paths.Boot())
	if err := root.MkdirAll(base, 0700); err != nil {
		return err
	}
	rel := filepath.Join(base, unit)
	if existing, err := root.ReadFile(rel); err == nil && !strings.HasPrefix(string(existing), domain.ManagedHeader) {
		return fmt.Errorf("existing unit lacks the envkit managed header")
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := state.Replace(ctx, root, rel, data); err != nil {
		return err
	}
	if opts.Linger {
		if err := (command.Runner{}).Stream(ctx, out, "/usr/bin/loginctl", "enable-linger"); err != nil {
			return err
		}
	}
	return (command.Runner{}).Stream(ctx, out, ctl, append(args, path)...)
}

func bootUnitName(name string) (string, error) {
	if !domain.Hostname(name) {
		return "", fmt.Errorf("invalid development hostname %q", name)
	}
	return "envkit-site-" + name + ".service", nil
}

func (s Systemd) render(opts domain.BootOptions) ([]byte, error) {
	for _, path := range []string{s.Paths.Root, s.Executable, opts.EnvFile} {
		if path != "" && (!filepath.IsAbs(path) || strings.ContainsAny(path, "\r\n\x00")) {
			return nil, fmt.Errorf("invalid startup path %q", path)
		}
	}
	var unit strings.Builder
	unit.WriteString(domain.ManagedHeader)
	fmt.Fprintf(&unit, "[Unit]\nDescription=envkit development site %s\nStartLimitIntervalSec=0\n\n[Service]\n", opts.Domain)
	fmt.Fprintf(&unit, "Environment=%s\n", quote("ENVKIT_HOME="+s.Paths.Root))
	if opts.EnvFile != "" {
		fmt.Fprintf(&unit, "EnvironmentFile=%s\n", quote(opts.EnvFile))
	}
	if opts.Firewalld {
		unit.WriteString("ExecStartPre=/usr/bin/systemctl is-active --quiet firewalld.service\n")
	}
	bin := quote(strings.ReplaceAll(s.Executable, "$", "$$"))
	if opts.WaitPort != 0 {
		fmt.Fprintf(&unit, "ExecStartPre=%s boot-check-port %d\n", bin, opts.WaitPort)
	}
	fmt.Fprintf(&unit, "ExecStart=%s dev %s\nRestart=on-failure\nRestartSec=10s\nKillMode=mixed\nTimeoutStopSec=20s\n\n[Install]\nWantedBy=default.target\n", bin, opts.Domain)
	return []byte(unit.String()), nil
}

func quote(value string) string { return strconv.Quote(strings.ReplaceAll(value, "%", "%%")) }

func WaitPort(ctx context.Context, port uint16) error {
	var d net.Dialer
	d.Timeout = 2 * time.Second
	conn, err := d.DialContext(ctx, "tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(port))))
	if err != nil {
		return err
	}
	return conn.Close()
}
