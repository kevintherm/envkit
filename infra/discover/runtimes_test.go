package discover

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/infra/paths"
)

func TestFlyEnvNodeLayout(t *testing.T) {
	dir := t.TempDir()
	fly := filepath.Join(dir, "FlyEnv")
	bin := filepath.Join(paths.FlyEnvApps(fly), "nodejs", "v22.15.0", "bin", "node")
	if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, nil, 0700); err != nil {
		t.Fatal(err)
	}
	scanner := Scanner{Paths: paths.Layout{Root: filepath.Join(dir, "devkit")}, FlyEnv: fly}
	got, err := scanner.Installed(context.Background(), boundary.Module{Name: "node", NestedApps: true,
		AppDir: "nodejs", Bins: map[string][]string{"node": {"bin/node"}}})
	if err != nil || len(got) != 1 || got[0].Version != "22.15.0" {
		t.Fatalf("node discovery = %+v, %v", got, err)
	}
}
