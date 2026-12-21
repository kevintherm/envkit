package paths

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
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
	for _, root := range []string{alias, filepath.Join(alias, "envkit"), scratch} {
		if _, err := (Layout{Root: root}).Open(context.Background(), true); err == nil {
			t.Fatalf("accepted overlapping state root %q", root)
		}
	}
}

func TestResolveKeepsExistingDevKitState(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ENVKIT_HOME", "")
	t.Setenv("DEVKIT_HOME", "")
	stateParent, newName, oldName := filepath.Join(home, ".local", "share"), "envkit", "devkit"
	if runtime.GOOS == "darwin" {
		stateParent, newName, oldName = filepath.Join(home, "Library"), "EnvKit", "DevKit"
	}
	newRoot, oldRoot := filepath.Join(stateParent, newName), filepath.Join(stateParent, oldName)
	check := func(want string) {
		t.Helper()
		if got := Resolve().Root; got != want {
			t.Fatalf("resolved %q, want %q", got, want)
		}
	}
	check(newRoot)
	if err := os.MkdirAll(oldRoot, 0700); err != nil {
		t.Fatal(err)
	}
	check(oldRoot)
	if err := os.Mkdir(newRoot, 0700); err != nil {
		t.Fatal(err)
	}
	check(newRoot)
	override := filepath.Join(home, "override")
	t.Setenv("DEVKIT_HOME", override)
	check(override)
	t.Setenv("ENVKIT_HOME", newRoot)
	check(newRoot)
}
