//go:build integration

package wire

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kevintherm/devkit/apps/devkit/internal/cli"
	"github.com/kevintherm/devkit/core/usecase"
)

func TestP3Runtimes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	scratch := t.TempDir()
	t.Setenv("DEVKIT_HOME", filepath.Join(scratch, "state"))
	inventory, services, sites, admin := Build()
	run := func(t *testing.T, ctx context.Context, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := cli.Run(ctx, args, &out, &stderr, inventory, services, sites, admin); code != 0 {
			t.Fatalf("%v failed (%d): %s%s", args, code, out.String(), stderr.String())
		}
		return out.String()
	}
	for _, name := range []string{"node", "go", "java", "rust", "swoole-cli"} {
		t.Run(name, func(t *testing.T) {
			m, err := inventory.Registry.Lookup(name)
			if err != nil {
				t.Fatal(err)
			}
			installs, err := inventory.Installed(ctx, name)
			if err != nil {
				t.Fatal(err)
			}
			if len(installs) == 0 {
				t.Skipf("%s binary unavailable", name)
			}
			selected := installs[len(installs)-1]
			run(t, ctx, "use", name, string(selected.Version))
			var env usecase.RuntimeEnvironment
			if err := json.Unmarshal([]byte(run(t, ctx, "env", name, "--json")), &env); err != nil || env.Version != selected.Version {
				t.Fatalf("selected %s = %+v, %v", name, env, err)
			}
			arg := "--version"
			if name == "go" {
				arg = "version"
			}
			if name == "swoole-cli" {
				arg = "-v"
			}
			probe, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(probe, filepath.Join(env.BinDir, filepath.Base(selected.Bins[m.Runtime])), arg)
			cmd.Dir = scratch
			cmd.Env = append(cmd.Environ(), "PATH="+env.BinDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			for key, value := range env.Vars {
				cmd.Env = append(cmd.Env, key+"="+value)
			}
			if output, err := cmd.CombinedOutput(); err != nil || len(output) == 0 {
				t.Fatalf("%s version probe: %v, %s", name, err, output)
			}
			if out := run(t, ctx, "status", name, "--json"); strings.Contains(out, `"state": "stopped"`) {
				t.Fatalf("runtime reported as a daemon: %s", out)
			}
		})
	}

	t.Run("roadrunner", func(t *testing.T) {
		installs, err := inventory.Installed(ctx, "roadrunner")
		if err != nil {
			t.Fatal(err)
		}
		if len(installs) == 0 {
			t.Skip("RoadRunner binary unavailable")
		}
		project := filepath.Join(scratch, "project")
		if err := os.MkdirAll(filepath.Join(project, "public"), 0700); err != nil {
			t.Fatal(err)
		}
		config := `version: "3"
fileserver:
  address: 127.0.0.1:8080
`
		configPath := filepath.Join(project, ".rr.yaml")
		if err := os.WriteFile(configPath, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, "public", "probe.txt"), []byte("p3 roadrunner"), 0600); err != nil {
			t.Fatal(err)
		}
		run(t, ctx, "config", "set", "roadrunner.root", project)
		port := freePort(t)
		defer func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			run(t, cleanup, "stop", "roadrunner")
		}()
		run(t, ctx, "start", "roadrunner", "--port", fmt.Sprint(port))
		checkResponse(t, ctx, siteClient(t, nil, ""), fmt.Sprintf("http://127.0.0.1:%d/probe.txt", port), "", 200, "p3 roadrunner")
		if status := run(t, ctx, "status", "roadrunner"); !strings.Contains(status, "running") {
			t.Fatalf("running RoadRunner missing from status: %s", status)
		}
		run(t, ctx, "stop", "roadrunner")
		if got, err := os.ReadFile(configPath); err != nil || string(got) != config {
			t.Fatalf("project config changed: %q, %v", got, err)
		}
	})
}
