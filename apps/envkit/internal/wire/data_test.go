//go:build integration

package wire

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestDataImport builds a fake FlyEnv tree with real MySQL and PostgreSQL
// data, imports it, and logs in with FlyEnv's credentials. envkit's own
// initialization would have set different ones.
func TestDataImport(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()
	scratch, err := os.MkdirTemp("", "dk-data-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	flyenv := filepath.Join(scratch, "FlyEnv")
	t.Setenv("FLYENV_HOME", flyenv)
	t.Setenv("ENVKIT_HOME", filepath.Join(scratch, "state"))
	bin := filepath.Join(scratch, "envkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/envkit").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	run := func(t *testing.T, name string, args ...string) (string, error) {
		t.Helper()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	must := func(t *testing.T, name string, args ...string) string {
		t.Helper()
		out, err := run(t, name, args...)
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return out
	}
	inventory, _, _, _ := Build()
	for _, db := range []struct{ module, client string }{
		{"mysql", "/opt/homebrew/opt/mysql/bin/mysql"},
		{"postgresql", "/opt/homebrew/opt/postgresql@16/bin/psql"},
	} {
		t.Run(db.module, func(t *testing.T) {
			installs, err := inventory.Installed(ctx, db.module)
			if err != nil || len(installs) == 0 {
				t.Skipf("%s unavailable", db.module)
			}
			if _, err := os.Stat(db.client); err != nil {
				t.Skipf("client %s unavailable", db.client)
			}
			install := installs[0]
			server := filepath.Join(flyenv, "server", db.module)
			if err := os.MkdirAll(server, 0700); err != nil {
				t.Fatal(err)
			}
			var source string
			if db.module == "mysql" {
				source = filepath.Join(server, "data-"+install.Version.MajorMinor())
				must(t, install.Bins["mysqld"], "--no-defaults", "--initialize-insecure", "--basedir="+install.Root, "--datadir="+source)
			} else {
				major, _, _ := strings.Cut(install.Version.MajorMinor(), ".")
				source = filepath.Join(server, "postgresql"+major)
				must(t, install.Bins["initdb"], "-D", source, "-U", "postgres", "--auth=trust", "--locale=C")
			}
			if out := must(t, bin, "data", "list-flyenv"); !strings.Contains(out, source) {
				t.Fatalf("list-flyenv:\n%s", out)
			}
			// A live PID in FlyEnv's pid file means FlyEnv's server may be writing.
			pidFile := filepath.Join(server, "mysql.pid")
			if db.module == "postgresql" {
				pidFile = filepath.Join(source, "postmaster.pid")
			}
			if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if out, err := run(t, bin, "data", "import-flyenv", db.module); err == nil || !strings.Contains(out, "in FlyEnv first") {
				t.Fatalf("import while FlyEnv runs: %v\n%s", err, out)
			}
			os.Remove(pidFile)
			must(t, bin, "data", "import-flyenv", db.module)
			if out, err := run(t, bin, "data", "import-flyenv", db.module); err == nil || !strings.Contains(out, "already has data") {
				t.Fatalf("second import: %v\n%s", err, out)
			}
			port := freePort(t)
			must(t, bin, "start", db.module, "--port", fmt.Sprint(port))
			defer func() {
				if out, err := run(t, bin, "stop", db.module); err != nil {
					t.Errorf("stop: %v\n%s", err, out)
				}
			}()
			if db.module == "mysql" {
				must(t, db.client, "-uroot", "--skip-password", "-h127.0.0.1", "-P"+fmt.Sprint(port), "-e", "SELECT 1")
			} else {
				must(t, db.client, "-h", "127.0.0.1", "-p", fmt.Sprint(port), "-U", "postgres", "-c", "SELECT 1")
			}
			t.Logf("%s logged in with FlyEnv's credentials after import", db.module)
		})
	}
}
