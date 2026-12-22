//go:build integration

package wire

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kevintherm/envkit/apps/envkit/internal/cli"
	"github.com/kevintherm/envkit/core/domain"
)

func TestSiteUpReusesNginxAndStartsSavedPHPStack(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	scratch, err := os.MkdirTemp("", "ek-site-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	t.Setenv("ENVKIT_HOME", scratch)
	linkTestArchives(t, scratch)
	inventory, services, sites, admin := Build()
	install, err := inventory.Installed(ctx, "nginx")
	if err != nil {
		t.Fatal(err)
	}
	if len(install) == 0 {
		t.Skip("nginx executable unavailable")
	}
	php, err := inventory.Installed(ctx, "php")
	if err != nil {
		t.Fatal(err)
	}
	var phpVersion string
	for _, item := range php {
		if item.Bins["php-fpm"] != "" && (phpVersion == "" || item.Version.MajorMinor() == "8.3") {
			phpVersion = item.Version.MajorMinor()
		}
	}
	if phpVersion == "" {
		t.Skip("PHP-FPM executable unavailable")
	}

	run := func(ctx context.Context, args ...string) (int, string, string) {
		var out, stderr bytes.Buffer
		code := cli.Run(ctx, args, &out, &stderr, inventory, services, sites, admin)
		return code, out.String(), stderr.String()
	}
	must := func(args ...string) string {
		t.Helper()
		code, out, stderr := run(ctx, args...)
		if code != 0 {
			t.Fatalf("envkit %v failed (%d): %s%s", args, code, out, stderr)
		}
		return out
	}
	stop := []string{"stop", "nginx", "php@" + phpVersion}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if code, _, stderr := run(cleanup, stop...); code != 0 {
			t.Errorf("stop stack: %s", stderr)
		}
	}()

	httpPort := freePort(t)
	occupied, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	tlsPort := occupied.Addr().(*net.TCPAddr).Port
	for httpPort == tlsPort {
		httpPort = freePort(t)
	}
	must("config", "set", "nginx.ports.main", fmt.Sprint(httpPort))
	must("config", "set", "nginx.ports.tls", fmt.Sprint(tlsPort))

	var dependencies []string
	for _, name := range []string{"mysql", "redis"} {
		installs, err := inventory.Installed(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		if len(installs) == 0 {
			t.Logf("%s skipped: executable unavailable", name)
			continue
		}
		must("config", "set", name+".ports.main", fmt.Sprint(freePort(t)))
		dependencies = append(dependencies, name)
		stop = append(stop, name)
	}

	root := filepath.Join(scratch, "public")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for file, body := range map[string]string{
		"index.html": "already running", "version.php": "<?php echo PHP_MAJOR_VERSION.'.'.PHP_MINOR_VERSION;",
	} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(scratch)
	must("site", "add", "static.test", "./public", "--start", "--no-hosts")
	httpURL := fmt.Sprintf("http://127.0.0.1:%d/index.html", httpPort)
	checkResponse(t, ctx, http.DefaultClient, httpURL, "static.test", 200, "already running")
	nginxPID := func() int {
		t.Helper()
		var status []struct{ Instances []domain.Status }
		if err := json.Unmarshal([]byte(must("status", "nginx", "--json")), &status); err != nil {
			t.Fatal(err)
		}
		for _, instance := range status[0].Instances {
			if instance.State == "running" {
				return instance.PID
			}
		}
		t.Fatal("missing running nginx instance")
		return 0
	}
	pid := nginxPID()
	const hostname = "php.dev.example.com"
	add := []string{"site", "add", hostname, "./public", "--php", phpVersion, "--tls", "--start", "--no-hosts"}
	if len(dependencies) > 0 {
		add = append(add, "--with", strings.Join(dependencies, ","))
	}
	code, _, stderr := run(ctx, add...)
	if code == 0 || !strings.Contains(stderr, "retry with envkit site up "+hostname) {
		t.Fatalf("site add with occupied TLS port = %d, %s", code, stderr)
	}
	checkResponse(t, ctx, http.DefaultClient, httpURL, "static.test", 200, "already running")
	if err := occupied.Close(); err != nil {
		t.Fatal(err)
	}
	must("site", "up", hostname, "--no-hosts")
	if after := nginxPID(); after != pid {
		t.Fatalf("nginx PID changed from %d to %d", pid, after)
	}

	pem, err := os.ReadFile(strings.TrimSpace(must("ca", "init")))
	if err != nil {
		t.Fatal(err)
	}
	trust := x509.NewCertPool()
	if !trust.AppendCertsFromPEM(pem) {
		t.Fatal("could not load the scratch CA")
	}
	base := fmt.Sprintf("https://127.0.0.1:%d", tlsPort)
	checkResponse(t, ctx, siteClient(t, trust, hostname), base+"/version.php", hostname, 200, phpVersion)

	for _, target := range dependencies {
		if out := must("status", target, "--json"); !strings.Contains(out, `"state": "running"`) {
			t.Fatalf("%s missing from running status: %s", target, out)
		}
	}
	frontend, backend := proxyFixture(t, "frontend"), proxyFixture(t, "backend")
	const proxy = "proxy.dev.example.com"
	must("site", "add", proxy, "./public", "--tls", "--proxy", "/="+frontend.URL,
		"--proxy", "/api="+backend.URL, "--start", "--no-hosts")
	client := siteClient(t, trust, proxy)
	checkResponse(t, ctx, client, base+"/", proxy, 200, "frontend / https")
	checkResponse(t, ctx, client, base+"/api/notes", proxy, 200, "backend /api/notes https")
	assertUpgrade(t, client, base, proxy)
	if after := nginxPID(); after != pid {
		t.Fatalf("nginx PID changed from %d to %d after adding the proxy site", pid, after)
	}
}
