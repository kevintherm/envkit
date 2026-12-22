package discover

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"time"

	"github.com/kevintherm/envkit/core/boundary"
)

func scanSystemPackage(ctx context.Context, m boundary.Module, add addInstall) error {
	if runtime.GOOS != "linux" {
		return nil
	}
	var binary string
	switch m.Name {
	case "python":
		binary = m.Runtime
	case "mariadb", "mongodb":
		binary = m.Service.Binary
	default:
		return nil
	}
	for _, root := range []string{"/usr", "/usr/local"} {
		for _, path := range m.Bins[binary] {
			bin := filepath.Join(root, path)
			if info, err := os.Stat(bin); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
				continue
			}
			probe, cancel := context.WithTimeout(ctx, 3*time.Second)
			output, err := exec.CommandContext(probe, bin, "--version").Output()
			cancel()
			if err != nil {
				continue
			}
			version := string(regexp.MustCompile(`[0-9]+\.[0-9]+\.[0-9]+`).Find(output))
			if version != "" {
				if err := add(root, version, "system"); err != nil {
					return err
				}
				break
			}
		}
	}
	return nil
}
