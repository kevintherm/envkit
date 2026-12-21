package serviceio

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// initMarker tells initialize that a data directory is ready.
const initMarker = ".devkit-initialized"

// ImportData copies src into dst, which must be absent or empty. The copy
// goes to a staging directory first, so a failed copy never leaves partial
// data where the service would start from it. On macOS, `cp -c` clones files
// on APFS, so even large data directories copy quickly and share blocks.
func (f Files) ImportData(ctx context.Context, src, dst string) error {
	name, err := f.relative(dst)
	if err != nil {
		return err
	}
	if info, err := os.Stat(src); err != nil || !info.IsDir() {
		return fmt.Errorf("import source %s is not a directory: %v", src, err)
	}
	root, err := f.Layout.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := f.directory(root, filepath.Dir(dst)); err != nil {
		return err
	}
	if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Remove only succeeds on an empty directory or a stray file.
		return fmt.Errorf("envkit already has data at %s; it is left untouched", dst)
	}
	staging := name + ".importing-" + rand.Text()[:8]
	stagingPath := filepath.Join(f.Layout.Root, staging)
	defer root.RemoveAll(staging)
	if err := copyTree(ctx, src, stagingPath); err != nil {
		return err
	}
	// A crashed server's lock file would make the new server refuse to start.
	for _, stale := range []string{"postmaster.pid"} {
		if err := root.Remove(filepath.Join(staging, stale)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := root.Chmod(staging, 0700); err != nil {
		return err
	}
	if err := root.WriteFile(filepath.Join(staging, initMarker), []byte("imported from "+src+"\n"), 0600); err != nil {
		return err
	}
	return root.Rename(staging, name)
}

func copyTree(ctx context.Context, src, dst string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Hour)
	defer cancel()
	attempts := [][]string{{"-a", "--reflink=auto"}}
	if runtime.GOOS == "darwin" {
		attempts = [][]string{{"-c", "-R", "-p"}, {"-R", "-p"}}
	}
	var last error
	for _, flags := range attempts {
		cmd := exec.CommandContext(ctx, "/bin/cp", append(flags, "--", src, dst)...)
		out, err := cmd.CombinedOutput()
		if err == nil {
			return nil
		}
		last = fmt.Errorf("copy %s: %w: %s", src, err, strings.TrimSpace(string(out)))
		_ = os.RemoveAll(dst)
	}
	return last
}
