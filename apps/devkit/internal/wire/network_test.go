//go:build integration

package wire

import (
	"context"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestP4Network(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	scratch, err := os.MkdirTemp("", "dk-net-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	state := filepath.Join(scratch, "state")
	t.Setenv("DEVKIT_HOME", state)
	t.Setenv("DEVKIT_SECRET_STORE", "file")
	t.Setenv("CAROOT", filepath.Join(scratch, "mkcert-root"))
	bin := filepath.Join(scratch, "devkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/devkit").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	run := func(ctx context.Context, args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	must := func(t *testing.T, args ...string) string {
		t.Helper()
		out, err := run(ctx, args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	stop := func(t *testing.T, target string) {
		cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if out, err := run(cleanup, "stop", target); err != nil {
			t.Errorf("stop %s: %v\n%s", target, err, out)
		}
	}
	inventory, _, _, _ := Build()
	installed := func(t *testing.T, name string) {
		t.Helper()
		if got, err := inventory.Installed(ctx, name); err != nil || len(got) == 0 {
			t.Skipf("%s binary unavailable (%v)", name, err)
		}
	}
	root := filepath.Join(scratch, "site")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("p4 static"), 0600); err != nil {
		t.Fatal(err)
	}
	must(t, "site", "add", "app.test", root, "--tls", "--ca", "mkcert", "--alias", "www.app.test")

	t.Run("mkcert", func(t *testing.T) {
		installed(t, "mkcert")
		installed(t, "nginx")
		if got := must(t, "mkcert", "caroot"); got != os.Getenv("CAROOT") {
			t.Fatalf("caroot = %q", got)
		}
		http, tls := freePort(t), freePort(t)
		must(t, "config", "set", "nginx.ports.tls", fmt.Sprint(tls))
		defer stop(t, "nginx")
		must(t, "start", "nginx", "--port", fmt.Sprint(http))
		pem, err := os.ReadFile(filepath.Join(os.Getenv("CAROOT"), "rootCA.pem"))
		pool := x509.NewCertPool()
		if err != nil || !pool.AppendCertsFromPEM(pem) {
			t.Fatalf("mkcert root: %v", err)
		}
		checkResponse(t, ctx, siteClient(t, pool, "www.app.test"), fmt.Sprintf("https://127.0.0.1:%d/", tls), "www.app.test", 200, "p4 static")
		if _, err := os.Stat(filepath.Join(state, "certs", "mkcert", "app.test.pem")); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("dns", func(t *testing.T) {
		port := freePort(t)
		must(t, "config", "set", "dns.ports.main", fmt.Sprint(port))
		defer stop(t, "dns")
		must(t, "start", "dns")
		records := filepath.Join(state, "server", "dns", "records.hosts")
		if err := os.WriteFile(records, []byte("10.1.2.3 *.wild.test\n"), 0600); err != nil {
			t.Fatal(err)
		}
		resolve(t, ctx, port, "www.app.test", "127.0.0.1")
		resolve(t, ctx, port, "a.wild.test", "10.1.2.3")
		resolve(t, ctx, port, "one.one.one.one", "1.1.1.1")
		if out := must(t, "status", "dns"); !strings.Contains(out, "running") {
			t.Fatalf("status = %s", out)
		}
	})

	t.Run("numa", func(t *testing.T) {
		installed(t, "numa")
		port, api := freePort(t), freePort(t)
		must(t, "config", "set", "numa.ports.main", fmt.Sprint(port))
		must(t, "config", "set", "numa.ports.api", fmt.Sprint(api))
		defer stop(t, "numa")
		must(t, "start", "numa")
		resolve(t, ctx, port, "app.test", "127.0.0.1")
		checkResponse(t, ctx, siteClient(t, nil, ""), fmt.Sprintf("http://127.0.0.1:%d/health", api), "", 200, "")
		// Numa creates services.json lazily but names its path in the banner.
		logs, err := os.ReadFile(filepath.Join(state, "logs", "numa.log"))
		if err != nil || !strings.Contains(string(logs), filepath.Join(state, "server", "numa", ".config", "numa")) {
			t.Fatalf("numa services path is outside devkit state: %v", err)
		}
	})

	t.Run("cloudflared", func(t *testing.T) {
		installed(t, "cloudflared")
		if out := must(t, "env", "cloudflared", "--json"); !strings.Contains(out, "bin_dir") {
			t.Fatalf("env = %s", out)
		}
		out, err := run(ctx, "start", "cloudflare-tunnel")
		if err == nil || !strings.Contains(out, "devkit tunnel account") {
			t.Fatalf("unconfigured tunnel start: %v\n%s", err, out)
		}
		must(t, "tunnel", "route", "add", "app.example.com", "http://127.0.0.1:8080", "--host-header", "app.test")
		if out := must(t, "tunnel", "route", "list"); !strings.Contains(out, "app.example.com") {
			t.Fatalf("routes = %s", out)
		}
		if out := must(t, "status", "cloudflare-tunnel"); strings.Contains(out, "running") {
			t.Fatalf("failed start left a process: %s", out)
		}
	})
}

// resolve queries devkit's resolver directly with the pure-Go client.
func resolve(t *testing.T, ctx context.Context, port int, name, want string) {
	t.Helper()
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, fmt.Sprintf("127.0.0.1:%d", port))
	}}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	addrs, err := r.LookupHost(ctx, name)
	if err != nil || !slices.Contains(addrs, want) {
		t.Fatalf("lookup %s = %v, %v; want %s", name, addrs, err, want)
	}
}
