// Package flyenvdata finds FlyEnv's database data directories. It never
// writes to FlyEnv's state (hard rule 1).
package flyenvdata

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kevintherm/devkit/core/domain"
)

// Source implements boundary.FlyEnvData for one FlyEnv root.
type Source struct{ Root string }

func (s Source) server(module string) string { return filepath.Join(s.Root, "server", module) }

// DataSources lists server/mysql/data-<major.minor> and
// server/postgresql/postgresql<major> (FlyEnv's Mysql and Postgresql modules).
func (s Source) DataSources(context.Context) ([]domain.FlyEnvData, error) {
	var out []domain.FlyEnvData
	for module, prefix := range map[string]string{"mysql": "data-", "postgresql": "postgresql"} {
		entries, err := os.ReadDir(s.server(module))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			version, ok := strings.CutPrefix(entry.Name(), prefix)
			if !ok || !entry.IsDir() || version == "" {
				continue
			}
			dir := filepath.Join(s.server(module), entry.Name())
			if module == "postgresql" {
				// PG_VERSION is authoritative; the directory name is FlyEnv's label.
				data, err := os.ReadFile(filepath.Join(dir, "PG_VERSION"))
				if err != nil {
					continue
				}
				version = strings.TrimSpace(string(data))
			}
			out = append(out, domain.FlyEnvData{Module: module, Version: version, Dir: dir})
		}
	}
	return out, nil
}

// InUse reports a live PID from FlyEnv's pid files, or a process whose
// command line names FlyEnv's server directory for the module.
func (s Source) InUse(ctx context.Context, src domain.FlyEnvData) (string, error) {
	pidFiles := map[string]string{
		"mysql":      filepath.Join(s.server("mysql"), "mysql.pid"),
		"postgresql": filepath.Join(src.Dir, "postmaster.pid"),
	}
	if pid := readPID(pidFiles[src.Module]); pid > 1 && alive(pid) {
		return fmt.Sprintf("%s names running PID %d", pidFiles[src.Module], pid), nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/ps", "-axww", "-o", "pid=,command=")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("list processes: %w", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, src.Dir) || strings.Contains(line, s.server(src.Module)+string(filepath.Separator)) {
			return "running process: " + strings.TrimSpace(line), nil
		}
	}
	return "", nil
}

func readPID(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	first, _, _ := strings.Cut(string(data), "\n")
	pid, _ := strconv.Atoi(strings.TrimSpace(first))
	return pid
}

func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
