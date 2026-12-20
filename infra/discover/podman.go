package discover

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// scanSystemPodman finds the podman.io installer's /opt/podman on macOS and
// the distribution package on Linux. Neither path carries a version, so it
// asks the binary; `podman --version` writes nothing.
func scanSystemPodman(ctx context.Context, add addInstall) error {
	root := "/opt/podman"
	if runtime.GOOS == "linux" {
		root = "/usr"
	}
	bin := filepath.Join(root, "bin", "podman")
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "--version").Output()
	if err != nil {
		return nil
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return nil
	}
	return add(root, fields[len(fields)-1], "system")
}
