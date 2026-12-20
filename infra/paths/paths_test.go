package paths

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenRejectsFlyEnvAlias(t *testing.T) {
	scratch := t.TempDir()
	fly := filepath.Join(scratch, "FlyEnv")
	if err := os.Mkdir(fly, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(scratch, "alias")
	if err := os.Symlink(fly, alias); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLYENV_HOME", fly)
	for _, root := range []string{alias, filepath.Join(alias, "devkit"), scratch} {
		if _, err := (Layout{Root: root}).Open(context.Background(), true); err == nil {
			t.Fatalf("accepted overlapping state root %q", root)
		}
	}
}
