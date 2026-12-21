package discover

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/infra/paths"
)

func TestInstalledDeduplicatesFlyEnvSelectionAndCellar(t *testing.T) {
	root := t.TempDir()
	cellar := filepath.Join(root, "Cellar")
	fly := filepath.Join(root, "FlyEnv")
	layout := paths.Layout{Root: filepath.Join(root, "envkit")}
	keg := filepath.Join(cellar, "php@8.3", "8.3.36_1")
	for _, dir := range []string{keg, filepath.Join(fly, "env"), filepath.Join(layout.Apps(), "php-8.4.0")} {
		if err := os.MkdirAll(filepath.Join(dir, "bin"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{keg, filepath.Join(layout.Apps(), "php-8.4.0")} {
		if err := os.WriteFile(filepath.Join(dir, "bin", "php"), nil, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(keg, paths.FlyEnvEnv(fly, "php")); err != nil {
		t.Fatal(err)
	}
	scanner := Scanner{Paths: layout, FlyEnv: fly, Cellars: []string{cellar}}
	module := boundary.Module{Name: "php", Formula: "php", Bins: map[string][]string{"php": {"bin/php"}}}
	got, err := scanner.Installed(context.Background(), module)
	if err != nil || len(got) != 2 || got[0].Source != "envkit" || got[1].Source != "homebrew" || got[1].Version != "8.3.36_1" {
		t.Fatalf("installs = %+v, %v", got, err)
	}
}

func TestFlyEnvWebServerLayouts(t *testing.T) {
	root := t.TempDir()
	fly := filepath.Join(root, "FlyEnv")
	scanner := Scanner{Paths: paths.Layout{Root: filepath.Join(root, "envkit")}, FlyEnv: fly}
	for _, fixture := range []struct {
		module boundary.Module
		path   string
	}{
		{boundary.Module{Name: "caddy", Prefixes: []string{"static-caddy"}, Bins: map[string][]string{"caddy": {"caddy"}}}, "static-caddy-2.11.9/caddy"},
		{boundary.Module{Name: "frankenphp", NestedApps: true, Bins: map[string][]string{"frankenphp": {"frankenphp"}}}, "frankenphp/1.14.2/frankenphp"},
	} {
		bin := filepath.Join(paths.FlyEnvApps(fly), fixture.path)
		if err := os.MkdirAll(filepath.Dir(bin), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(bin, nil, 0700); err != nil {
			t.Fatal(err)
		}
		installs, err := scanner.Installed(context.Background(), fixture.module)
		if err != nil || len(installs) != 1 || installs[0].Source != "flyenv" || installs[0].Bins[fixture.module.Name] == "" {
			t.Fatalf("%s installs = %+v, %v", fixture.module.Name, installs, err)
		}
	}
}
