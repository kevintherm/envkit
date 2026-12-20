//go:build integration

package proc

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/paths"
)

// TestElevatedLifecycle swaps sudo for a direct exec: the daemonize, PID
// adoption and signal-through-elevation paths are the same.
func TestElevatedLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	layout := paths.Layout{Root: t.TempDir()}
	var calls [][]string
	runner := Runner{Paths: layout, Elevate: func(ctx context.Context, reason string, args ...string) error {
		if reason == "" {
			t.Error("elevation without a reason")
		}
		calls = append(calls, args)
		return exec.CommandContext(ctx, args[0], args[1:]...).Run()
	}}
	marker := filepath.Join(layout.Server("daemon"), "daemon.conf")
	pidFile := filepath.Join(layout.Run(), "daemon.native.pid")
	// The parent backgrounds a child that keeps the marker, writes its PID and exits.
	script := `/bin/sh -c 'sleep 30; :' "$0" </dev/null >/dev/null 2>&1 & echo $! > "$1"`
	spec := domain.ProcessSpec{ID: "daemon", Bin: "/bin/sh", Args: []string{"-c", script, marker, pidFile}, Marker: marker,
		Elevation: &domain.Elevation{Reason: "test", PIDFile: pidFile}}
	started, err := runner.Start(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runner.Stop(context.Background(), spec.ID, domain.Terminate) })
	if got, err := runner.Status(ctx, spec.ID); err != nil || got.PID != started.PID || got.State != "running" {
		t.Fatalf("status = %+v, %v", got, err)
	}
	if err := runner.Stop(ctx, spec.ID, domain.Terminate); err != nil {
		t.Fatal(err)
	}
	last := calls[len(calls)-1]
	if !slices.Equal(last[:2], []string{"/bin/kill", "-15"}) || last[2] != strconv.Itoa(started.PID) {
		t.Fatalf("stop ran %q", last)
	}
	if got, _ := runner.Status(ctx, spec.ID); got.State != "stopped" {
		t.Fatalf("status after stop = %+v", got)
	}
	spec.Elevation.PIDFile = filepath.Join(layout.Root, "elsewhere.pid")
	if _, err := runner.Start(ctx, spec); err == nil {
		t.Fatal("accepted a PID file outside the run directory")
	}
	if len(calls) != 2 {
		t.Fatalf("elevated %d times, want 2", len(calls))
	}
	_ = os.Remove(pidFile)
}
