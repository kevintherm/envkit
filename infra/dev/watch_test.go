package dev

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSourceSnapshotTracksOnlyGoInputs(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	web := filepath.Join(root, "web")
	for _, dir := range []string{web, filepath.Join(root, "node_modules"), filepath.Join(root, ".git")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "main.go"), "package main\n")
	snapshot := func() string {
		t.Helper()
		got, err := sourceSnapshot(ctx, root, web)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	base := snapshot()
	write(filepath.Join(web, "app.go"), "frontend tree")
	write(filepath.Join(root, "node_modules", "x.go"), "dependency")
	write(filepath.Join(root, ".git", "HEAD.go"), "vcs")
	write(filepath.Join(root, "README.md"), "docs")
	if got := snapshot(); got != base {
		t.Fatal("ignored files changed the snapshot")
	}
	later := time.Now().Add(time.Second)
	write(filepath.Join(root, "main.go"), "package main\n\nfunc main() {}\n")
	if err := os.Chtimes(filepath.Join(root, "main.go"), later, later); err != nil {
		t.Fatal(err)
	}
	if got := snapshot(); got == base {
		t.Fatal("a Go edit did not change the snapshot")
	}
	changed := snapshot()
	write(filepath.Join(root, "go.mod"), "module example\n")
	if got := snapshot(); got == changed {
		t.Fatal("go.mod did not change the snapshot")
	}
}
