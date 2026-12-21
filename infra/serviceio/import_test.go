package serviceio

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/infra/paths"
)

func TestImportData(t *testing.T) {
	ctx := context.Background()
	src, state := t.TempDir(), t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(src, "db"), 0755))
	must(os.WriteFile(filepath.Join(src, "db", "t.ibd"), []byte("rows"), 0640))
	must(os.WriteFile(filepath.Join(src, "postmaster.pid"), []byte("99999\n"), 0600))
	before, err := os.ReadDir(src)
	must(err)
	files := Files{Layout: paths.Layout{Root: state}}
	dst := filepath.Join(state, "data", "mysql", "26.10")
	must(os.MkdirAll(dst, 0700)) // an empty target is fine
	must(files.ImportData(ctx, src, dst))
	if got, err := os.ReadFile(filepath.Join(dst, "db", "t.ibd")); err != nil || string(got) != "rows" {
		t.Fatalf("copied file = %q, %v", got, err)
	}
	if info, err := os.Stat(dst); err != nil || info.Mode().Perm() != 0700 {
		t.Fatalf("target mode = %v, %v", info.Mode(), err)
	}
	if _, err := os.Stat(filepath.Join(dst, initMarker)); err != nil {
		t.Fatalf("missing init marker: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "postmaster.pid")); !os.IsNotExist(err) {
		t.Fatalf("stale lock file copied: %v", err)
	}
	after, err := os.ReadDir(src)
	must(err)
	if len(after) != len(before) {
		t.Fatal("source changed")
	}
	if err := files.ImportData(ctx, src, dst); err == nil || !strings.Contains(err.Error(), "already has data") {
		t.Fatalf("second import = %v", err)
	}
	if err := files.ImportData(ctx, src, filepath.Join(t.TempDir(), "outside")); err == nil {
		t.Fatal("imported outside ENVKIT_HOME")
	}
	leftovers, _ := filepath.Glob(filepath.Join(state, "data", "mysql", "*.importing-*"))
	if len(leftovers) != 0 {
		t.Fatalf("staging left behind: %q", leftovers)
	}
}
