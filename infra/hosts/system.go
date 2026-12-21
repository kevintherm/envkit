package hosts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/sudo"
)

func Sync(ctx context.Context, names []string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	body, err := json.Marshal(names)
	if err != nil {
		return err
	}
	return sudo.Run(ctx, "Updating the envkit block in /etc/hosts requires administrator access.",
		bytes.NewReader(body), self, "hosts", "apply-managed")
}

func Apply(ctx context.Context, input io.Reader) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("hosts apply requires administrator access")
	}
	var names []string
	if err := json.NewDecoder(io.LimitReader(input, 1<<20)).Decode(&names); err != nil {
		return err
	}
	path, err := paths.ResolveSystemHosts()
	if err != nil {
		return err
	}
	return updateFile(ctx, path, names)
}

func updateFile(ctx context.Context, path string, names []string) error {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	old, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	updated, err := replace(string(old), names)
	if err != nil || updated == string(old) {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("system hosts path is not a regular file")
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".envkit-hosts-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	stat := info.Sys().(*syscall.Stat_t)
	if err := file.Chown(int(stat.Uid), int(stat.Gid)); err != nil {
		return err
	}
	if err := file.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if _, err := io.WriteString(file, updated); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(old, current) {
		return fmt.Errorf("system hosts changed during sync; rerun hosts sync")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
