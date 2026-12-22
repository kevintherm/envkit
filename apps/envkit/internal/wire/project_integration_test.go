//go:build integration

package wire

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestManagedProject(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	scratch := t.TempDir()
	t.Setenv("ENVKIT_HOME", filepath.Join(scratch, "state"))
	i, _, _, _ := Build()
	installs, err := i.Installed(ctx, "python")
	if err != nil {
		t.Fatal(err)
	}
	if len(installs) == 0 {
		t.Skip("Python binary unavailable")
	}
	bin := filepath.Join(scratch, "envkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/envkit").CombinedOutput(); err != nil {
		t.Fatalf("build envkit: %v\n%s", err, out)
	}
	run := func(args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("envkit %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	port := fmt.Sprint(freePort(t))
	project := filepath.Join(scratch, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "index.html"), []byte("profile worked"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".env"), []byte("EXAMPLE='literal $value'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run("project", "add", "web", project, "--port", port, "--env-file", ".env", "--runtime", "python@"+string(installs[0].Version), "--", "python3", "-m", "http.server", port, "--bind", "127.0.0.1")
	if got := run("project", "run", "web", "--", "python3", "-c", `import os; print(os.environ['EXAMPLE'])`); got != "literal $value" {
		t.Fatalf("project environment = %q", got)
	}
	run("group", "create", "stack", "project:web")
	t.Cleanup(func() {
		stop, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if out, err := exec.CommandContext(stop, bin, "project", "stop", "web").CombinedOutput(); err != nil {
			t.Errorf("stop project: %v %s", err, out)
		}
	})
	run("group", "up", "stack")
	if got := run("project", "status", "web"); !strings.Contains(got, "running") {
		t.Fatalf("project status = %q", got)
	}
	checkResponse(t, ctx, http.DefaultClient, "http://127.0.0.1:"+port+"/", "", 200, "profile worked")
	if out := run("logs", "project:web"); !strings.Contains(out, `GET / HTTP/1.1`) {
		t.Fatalf("project log = %q", out)
	}
	run("group", "down", "stack")
	if got := run("project", "status", "web"); !strings.Contains(got, "stopped") {
		t.Fatalf("project status after stop = %q", got)
	}
}
