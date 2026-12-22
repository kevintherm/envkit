//go:build integration

package wire

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestP2WebServers(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	scratch, err := os.MkdirTemp("", "dk-web-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	home := filepath.Join(scratch, "state")
	t.Setenv("ENVKIT_HOME", home)
	linkTestArchives(t, home)
	bin := filepath.Join(scratch, "envkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/envkit").CombinedOutput(); err != nil {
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
		t.Helper()
		cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if out, err := run(cleanup, "stop", target); err != nil {
			t.Errorf("stop %s: %v\n%s", target, err, out)
		}
	}
	root := filepath.Join(scratch, "web root")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for name, contents := range map[string]string{"index.php": "<?php echo 'p2 php';", "index.html": "p2 static", ".env": "hidden fixture"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}

	inventory, _, _, _ := Build()
	phpVersion := ""
	phpInstalls, err := inventory.Installed(ctx, "php")
	if err != nil {
		t.Fatal(err)
	}
	for _, install := range phpInstalls {
		if install.Bins["php-fpm"] != "" {
			phpVersion = install.Version.MajorMinor()
			break
		}
	}
	if phpVersion != "" {
		target := "php@" + phpVersion
		defer stop(t, target)
		must(t, "start", target)
	}
	ca, err := os.ReadFile(must(t, "ca", "init"))
	if err != nil {
		t.Fatal(err)
	}
	trust := x509.NewCertPool()
	if !trust.AppendCertsFromPEM(ca) {
		t.Fatal("invalid envkit CA")
	}

	for _, name := range []string{"apache", "caddy", "frankenphp"} {
		t.Run(name, func(t *testing.T) {
			installs, err := inventory.Installed(ctx, name)
			if err != nil {
				t.Fatal(err)
			}
			if len(installs) == 0 {
				t.Skipf("%s binary unavailable", name)
			}
			defer stop(t, name)
			host := name + ".test"
			args := []string{"site", "add", host, root, "--server", name, "--tls"}
			want := "p2 static"
			if name == "frankenphp" {
				want = "p2 php"
			} else if phpVersion != "" {
				args = append(args, "--php", phpVersion)
				want = "p2 php"
			}
			must(t, args...)
			httpPort, tlsPort := freePort(t), freePort(t)
			for tlsPort == httpPort {
				tlsPort = freePort(t)
			}
			must(t, "config", "set", name+".ports.main", fmt.Sprint(httpPort))
			must(t, "config", "set", name+".ports.tls", fmt.Sprint(tlsPort))
			must(t, "start", name)
			if out := must(t, "status", name); !strings.Contains(out, "running") {
				t.Fatalf("running instance missing from status: %s", out)
			}
			client := siteClient(t, trust, host)
			checkResponse(t, ctx, client, fmt.Sprintf("http://127.0.0.1:%d/", httpPort), host, 200, want)
			checkResponse(t, ctx, client, fmt.Sprintf("https://127.0.0.1:%d/", tlsPort), host, 200, want)
			must(t, "restart", name)
			checkResponse(t, ctx, client, fmt.Sprintf("https://127.0.0.1:%d/", tlsPort), host, 200, want)
			must(t, "stop", name)
		})
	}

	t.Run("http-serve", func(t *testing.T) {
		defer stop(t, "http-serve")
		occupied, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer occupied.Close()
		port := occupied.Addr().(*net.TCPAddr).Port
		must(t, "config", "set", "http-serve.root", root)
		out, err := run(ctx, "start", "http-serve", "--port", fmt.Sprint(port))
		if err == nil || !strings.Contains(out, "port in use") {
			t.Fatalf("occupied port was accepted: %s", out)
		}
		occupied.Close()
		must(t, "start", "http-serve", "--port", fmt.Sprint(port))
		base := fmt.Sprintf("http://127.0.0.1:%d", port)
		client := siteClient(t, nil, "")
		checkResponse(t, ctx, client, base+"/", "", 200, "p2 static")
		checkResponse(t, ctx, client, base+"/", "unrelated.test", 404, "")
		checkResponse(t, ctx, client, base+"/.env", "", 404, "")
		checkResponse(t, ctx, client, base+"/index.php", "", 404, "")
		must(t, "stop", "http-serve")
		if out := must(t, "status", "http-serve"); !strings.Contains(out, "stopped") {
			t.Fatalf("stopped instance missing from status: %s", out)
		}
	})
}

func linkTestArchives(t *testing.T, home string) {
	t.Helper()
	if apps := os.Getenv("ENVKIT_TEST_ARCHIVES"); apps != "" {
		if err := os.MkdirAll(home, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(apps, filepath.Join(home, "app")); err != nil {
			t.Fatal(err)
		}
	}
}

func siteClient(t *testing.T, trust *x509.CertPool, host string) *http.Client {
	t.Helper()
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: trust, ServerName: host}}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport, Timeout: 5 * time.Second}
}

func checkResponse(t *testing.T, ctx context.Context, client *http.Client, url, host string, status int, want string) {
	t.Helper()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Host = host
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != status || (want != "" && string(body) != want) {
		t.Fatalf("GET %s: status=%d body=%q err=%v", url, response.StatusCode, body, err)
	}
}
