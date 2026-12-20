package discover

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/kevintherm/devkit/infra/paths"
)

func apacheLibrary(root string, candidates []string) string {
	for _, location := range candidates {
		if !filepath.IsLocal(location) {
			continue
		}
		dir := filepath.Join(root, location)
		if info, err := os.Stat(filepath.Join(dir, "mod_authz_core.so")); err == nil && info.Mode().IsRegular() {
			return dir
		}
	}
	return ""
}

func scanSystemApache(ctx context.Context, add addInstall) error {
	root := paths.SystemApacheRoot()
	for _, name := range []string{"httpd", "apache2"} {
		bin := filepath.Join(root, "sbin", name)
		if _, err := os.Stat(bin); errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		probe, cancel := context.WithTimeout(ctx, 2*time.Second)
		output, err := exec.CommandContext(probe, bin, "-v").Output()
		cancel()
		if err != nil {
			return fmt.Errorf("read system Apache version: %w", err)
		}
		for _, field := range strings.Fields(string(output)) {
			if version, ok := strings.CutPrefix(field, "Apache/"); ok {
				return add(root, version, "system")
			}
		}
		return fmt.Errorf("system Apache at %s returned an unrecognized version", bin)
	}
	return nil
}
