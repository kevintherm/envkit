//go:build integration

package wire

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestP5Storage(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	scratch, err := os.MkdirTemp("", "dk-p5-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	state := filepath.Join(scratch, "state")
	t.Setenv("DEVKIT_HOME", state)
	bin := filepath.Join(scratch, "devkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/devkit").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	run := func(ctx context.Context, stdin string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	must := func(t *testing.T, args ...string) string {
		t.Helper()
		out, err := run(ctx, "", args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	start := func(t *testing.T, name string, ports ...string) {
		t.Helper()
		for _, port := range ports {
			must(t, "config", "set", name+".ports."+port, fmt.Sprint(freePort(t)))
		}
		main := freePort(t)
		must(t, "start", name, "--port", fmt.Sprint(main))
		t.Cleanup(func() {
			cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if out, err := run(cleanup, "", "stop", name); err != nil {
				t.Errorf("stop %s: %v\n%s", name, err, out)
			}
		})
		t.Setenv("P5_PORT", fmt.Sprint(main))
	}
	// RustFS has no Homebrew formula: a staged Cellar copy stands in for a
	// devkit app install (scripts/smoke.sh sets HOMEBREW_CELLAR).
	if staged, _ := filepath.Glob(filepath.Join(os.Getenv("HOMEBREW_CELLAR"), "rustfs", "*")); len(staged) > 0 {
		app := filepath.Join(state, "app", "rustfs")
		if err := os.MkdirAll(app, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(staged[0], filepath.Join(app, filepath.Base(staged[0]))); err != nil {
			t.Fatal(err)
		}
	}
	inventory, _, _, _ := Build()
	installed := func(t *testing.T, name string) {
		t.Helper()
		if got, err := inventory.Installed(ctx, name); err != nil || len(got) == 0 {
			t.Skipf("%s binary unavailable (%v)", name, err)
		}
	}
	get := func(t *testing.T, url string) string {
		t.Helper()
		resp, err := http.Get(url)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d: %s", url, resp.StatusCode, body)
		}
		return string(body)
	}
	setting := func(t *testing.T, key string) string { return must(t, "config", "get", key) }

	t.Run("mailpit", func(t *testing.T) {
		installed(t, "mailpit")
		start(t, "mailpit", "smtp")
		smtpAddr := "127.0.0.1:" + setting(t, "mailpit.ports.smtp")
		msg := "Subject: p5 hello\r\n\r\nbody\r\n"
		auth := smtp.PlainAuth("", "app", "secret", "127.0.0.1")
		if err := smtp.SendMail(smtpAddr, auth, "app@devkit.test", []string{"dev@devkit.test"}, []byte(msg)); err != nil {
			t.Fatal(err)
		}
		if body := get(t, "http://127.0.0.1:"+os.Getenv("P5_PORT")+"/api/v1/messages"); !strings.Contains(body, "p5 hello") {
			t.Fatalf("message not stored: %s", body)
		}
	})
	for _, store := range []struct{ name, health string }{
		{"minio", "/minio/health/live"}, {"rustfs", "/health"},
	} {
		t.Run(store.name, func(t *testing.T) {
			installed(t, store.name)
			start(t, store.name, "console")
			get(t, "http://127.0.0.1:"+os.Getenv("P5_PORT")+store.health)
			if out := must(t, "status"); !strings.Contains(out, store.name) || !strings.Contains(out, "running") {
				t.Fatalf("status:\n%s", out)
			}
		})
	}
	ftpHome := filepath.Join(scratch, "ftp-home")
	if err := os.MkdirAll(ftpHome, 0700); err != nil {
		t.Fatal(err)
	}
	if out, err := run(ctx, "ftp-password-1\n", "ftp", "user", "add", "alice", ftpHome); err != nil {
		t.Fatalf("ftp user add: %v\n%s", err, out)
	}
	if out := must(t, "ftp", "user", "list"); !strings.Contains(out, "alice") || strings.Contains(out, "argon2") {
		t.Fatalf("ftp user list:\n%s", out)
	}
	upload := func(t *testing.T, name string) {
		t.Helper()
		src := filepath.Join(scratch, name+".txt")
		if err := os.WriteFile(src, []byte("via "+name), 0600); err != nil {
			t.Fatal(err)
		}
		url := "ftp://alice:ftp-password-1@127.0.0.1:" + os.Getenv("P5_PORT") + "/"
		if out, err := exec.CommandContext(ctx, "curl", "-sS", "--max-time", "10", "-T", src, url).CombinedOutput(); err != nil {
			t.Fatalf("curl upload: %v\n%s", err, out)
		}
		if got, err := os.ReadFile(filepath.Join(ftpHome, name+".txt")); err != nil || string(got) != "via "+name {
			t.Fatalf("uploaded file = %q, %v", got, err)
		}
		bad := "ftp://alice:wrong-password@127.0.0.1:" + os.Getenv("P5_PORT") + "/"
		if err := exec.CommandContext(ctx, "curl", "-sS", "--max-time", "10", "--list-only", bad).Run(); err == nil {
			t.Fatal("wrong password was accepted")
		}
	}
	t.Run("ftp-srv", func(t *testing.T) {
		start(t, "ftp-srv")
		upload(t, "ftp-srv")
	})
	t.Run("pure-ftpd", func(t *testing.T) {
		installed(t, "pure-ftpd")
		if err := exec.CommandContext(ctx, "/usr/bin/sudo", "-n", "true").Run(); err != nil {
			t.Skip("pure-ftpd starts through sudo; run `sudo -v` first to include it")
		}
		start(t, "pure-ftpd")
		upload(t, "pure-ftpd")
	})
}
