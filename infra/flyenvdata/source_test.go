package flyenvdata

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestDataSourcesAndInUse(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	mysql := filepath.Join(root, "server", "mysql", "data-26.10")
	pg := filepath.Join(root, "server", "postgresql", "postgresql16")
	for _, dir := range []string{mysql, pg, filepath.Join(root, "server", "postgresql", "postgresql15")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(pg, "PG_VERSION"), []byte("16\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s := Source{Root: root}
	got, err := s.DataSources(ctx)
	if err != nil || len(got) != 2 {
		t.Fatalf("sources = %+v, %v", got, err)
	}
	src := domain.FlyEnvData{Module: "postgresql", Version: "16", Dir: pg}
	if reason, err := s.InUse(ctx, src); err != nil || reason != "" {
		t.Fatalf("idle data reported in use: %q, %v", reason, err)
	}
	// This test process is alive, so its PID in postmaster.pid means "running".
	if err := os.WriteFile(filepath.Join(pg, "postmaster.pid"), []byte(strconv.Itoa(os.Getpid())+"\n"+pg+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if reason, err := s.InUse(ctx, src); err != nil || reason == "" {
		t.Fatalf("live postmaster not detected: %q, %v", reason, err)
	}
	if _, err := s.DataSources(ctx); err != nil {
		t.Fatal(err)
	}
	if sources, _ := (Source{Root: filepath.Join(root, "missing")}).DataSources(ctx); len(sources) != 0 {
		t.Fatalf("missing root = %+v", sources)
	}
}
