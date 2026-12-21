//go:build integration

package proc

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

func TestLifecycle(t *testing.T) {
	if _, err := os.Stat("/bin/cat"); err != nil {
		t.Skipf("cat required: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	layout := paths.Layout{Root: t.TempDir()}
	runner := Runner{Paths: layout}
	marker := filepath.Join(layout.Root, "input")
	if err := syscall.Mkfifo(marker, 0600); err != nil {
		t.Fatal(err)
	}
	spec := domain.ProcessSpec{ID: "test", Bin: "/bin/cat", Args: []string{marker}, Marker: marker}
	started, err := runner.Start(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runner.Stop(context.Background(), spec.ID, domain.Terminate) })
	if _, err := runner.Start(ctx, spec); err == nil {
		t.Fatal("second start succeeded")
	}
	got, err := runner.Status(ctx, spec.ID)
	if err != nil || got != started || got.State != "running" {
		t.Fatalf("status = %+v, %v", got, err)
	}
	if err := runner.Stop(ctx, spec.ID, domain.Terminate); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(layout.PidFile(string(spec.ID))); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("PID file remains: %v", err)
	}
}

func TestStopRejectsRecordWithoutMarkerInProcess(t *testing.T) {
	ctx := context.Background()
	layout := paths.Layout{Root: t.TempDir()}
	runner := Runner{Paths: layout}
	id := domain.InstanceID("foreign")
	dir, err := runner.open(ctx, id, true)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	current, err := inspect(ctx, os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(record{PID: os.Getpid(), Started: current.started, Marker: layout.Server("foreign")})
	if err != nil {
		t.Fatal(err)
	}
	path := layout.PidFile(string(id))
	if err := dir.WriteFile(filepath.Base(path), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := runner.Stop(ctx, id, domain.Terminate); !errors.Is(err, domain.ErrNotOwned) {
		t.Fatalf("unowned stop returned %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("unowned process's record was removed: %v", err)
	}
}
