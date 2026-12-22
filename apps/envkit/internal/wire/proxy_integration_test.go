//go:build integration

package wire

import (
	"context"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProxyParity(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	scratch, err := os.MkdirTemp("/tmp", "ek-proxy-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(scratch) })
	t.Setenv("ENVKIT_HOME", scratch)
	linkTestArchives(t, scratch)
	bin := filepath.Join(scratch, "envkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/envkit").CombinedOutput(); err != nil {
		t.Fatalf("build envkit: %v\n%s", err, out)
	}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("envkit %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	cert, err := os.ReadFile(run(t, "ca", "init"))
	if err != nil {
		t.Fatal(err)
	}
	trust := x509.NewCertPool()
	if !trust.AppendCertsFromPEM(cert) {
		t.Fatal("could not load envkit CA")
	}
	webRoot := filepath.Join(scratch, "site")
	if err := os.Mkdir(webRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webRoot, "index.html"), []byte("static fallback"), 0600); err != nil {
		t.Fatal(err)
	}
	inventory, _, _, _ := Build()
	for _, server := range []string{"nginx", "apache", "caddy", "frankenphp"} {
		t.Run(server, func(t *testing.T) {
			installs, err := inventory.Installed(ctx, server)
			if err != nil {
				t.Fatal(err)
			}
			if len(installs) == 0 {
				t.Skipf("%s binary unavailable", server)
			}
			frontend := proxyFixture(t, "frontend")
			api := proxyFixture(t, "API")
			frontendPort := frontend.Listener.Addr().(*net.TCPAddr).Port
			backendPort := api.Listener.Addr().(*net.TCPAddr).Port
			host, plain := "dev-"+server+".example.net", "site-"+server+".test"
			run(t, "site", "add", plain, webRoot, "--server", server, "--tls", "--proxy", "/extra="+api.URL)
			run(t, "dev", "init", host, "--server", server, "--frontend-port", fmt.Sprint(frontendPort), "--backend-port", fmt.Sprint(backendPort))
			httpPort, tlsPort := freePort(t), freePort(t)
			for httpPort == tlsPort {
				tlsPort = freePort(t)
			}
			run(t, "config", "set", server+".ports.main", fmt.Sprint(httpPort))
			run(t, "config", "set", server+".ports.tls", fmt.Sprint(tlsPort))
			t.Cleanup(func() {
				stop, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				if out, err := exec.CommandContext(stop, bin, "stop", server).CombinedOutput(); err != nil {
					t.Errorf("stop %s: %v %s", server, err, out)
				}
			})
			run(t, "start", server)
			base := fmt.Sprintf("https://127.0.0.1:%d", tlsPort)
			client := siteClient(t, trust, host)
			checkResponse(t, ctx, client, base+"/api?query=1", host, 200, "API /api?query=1 https")
			checkResponse(t, ctx, client, base+"/api/users", host, 200, "API /api/users https")
			checkResponse(t, ctx, client, base+"/apian", host, 200, "frontend /apian https")
			checkResponse(t, ctx, client, base+"/node_modules/.vite/client.js", host, 200, "frontend /node_modules/.vite/client.js https")
			assertUpgrade(t, client, base, host)
			standard := siteClient(t, trust, plain)
			checkResponse(t, ctx, standard, base+"/extra/path", plain, 200, "API /extra/path https")
			checkResponse(t, ctx, standard, base+"/index.html", plain, 200, "static fallback")
		})
	}
}

func proxyFixture(t *testing.T, label string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") == "websocket" && strings.EqualFold(r.Header.Get("Connection"), "upgrade") {
			w.Header().Set("Upgrade", "websocket")
			w.Header().Set("Connection", "Upgrade")
			w.WriteHeader(http.StatusSwitchingProtocols)
			return
		}
		fmt.Fprintf(w, "%s %s %s", label, r.URL.RequestURI(), r.Header.Get("X-Forwarded-Proto"))
	}))
	t.Cleanup(server.Close)
	return server
}

func assertUpgrade(t *testing.T, client *http.Client, base, host string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+"/hmr", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("WebSocket response: %s", res.Status)
	}
}
