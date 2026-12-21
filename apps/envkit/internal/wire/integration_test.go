//go:build integration

package wire

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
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

func TestP1Stack(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	scratch, err := os.MkdirTemp("", "dk-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	t.Setenv("ENVKIT_HOME", scratch)
	inventory, services, sites, admin := Build()
	available := make(map[string]bool)
	var php string
	for _, m := range inventory.Modules() {
		if m.Service == nil {
			continue
		}
		installs, err := inventory.Installed(ctx, m.Name)
		if err != nil {
			t.Fatal(err)
		}
		for _, install := range installs {
			if install.Bins[m.Service.Binary] == "" {
				continue
			}
			available[m.Name] = true
			if m.Name == "php" {
				php = install.Version.MajorMinor()
			}
			break
		}
	}
	if !available["nginx"] || php == "" {
		t.Skip("nginx and PHP-FPM binaries are required for the end-to-end P1 smoke")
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
			t.Fatalf("%v failed (%d): %s%s", args, code, out, stderr)
		}
		return out
	}
	must("use", "php", php)
	var selected struct{ Version domain.Version }
	if err := json.Unmarshal([]byte(must("env", "--json")), &selected); err != nil || selected.Version.MajorMinor() != php {
		t.Fatalf("selected PHP = %q, %v", selected.Version, err)
	}
	httpPort, httpsPort := freePort(t), freePort(t)
	ports := map[string]int{"nginx": httpPort}
	must("config", "set", "nginx.ports.main", fmt.Sprint(httpPort))
	must("config", "set", "nginx.ports.tls", fmt.Sprint(httpsPort))
	project := filepath.Join(scratch, "project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "index.php"), []byte("<?php echo 'envkit-php';"), 0600); err != nil {
		t.Fatal(err)
	}
	must("site", "add", "prototype.test", project, "--php", php, "--tls")
	members := []string{"php@" + php, "nginx"}
	for _, name := range []string{"mysql", "postgresql", "redis"} {
		if !available[name] {
			t.Logf("%s lifecycle skipped: executable absent", name)
			continue
		}
		ports[name] = freePort(t)
		must("config", "set", name+".ports.main", fmt.Sprint(ports[name]))
		members = append(members, name)
	}
	group := append([]string{"group", "create", "prototype"}, members...)
	must(group...)
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 75*time.Second)
		defer cancel()
		if code, _, stderr := run(cleanup, "group", "down", "prototype"); code != 0 {
			t.Errorf("group cleanup: %s", stderr)
		}
	}()
	must("group", "up", "prototype")
	for _, name := range members {
		var rows []struct{ Instances []domain.Status }
		if err := json.Unmarshal([]byte(must("status", strings.Split(name, "@")[0], "--json")), &rows); err != nil {
			t.Fatal(err)
		}
		running := false
		for _, row := range rows {
			for _, service := range row.Instances {
				running = running || service.State == "running"
			}
		}
		if !running {
			t.Fatalf("%s missing from running status", name)
		}
	}
	caPath := strings.TrimSpace(must("ca", "init"))
	pem, err := os.ReadFile(caPath)
	if err != nil {
		t.Fatal(err)
	}
	root := x509.NewCertPool()
	if !root.AppendCertsFromPEM(pem) {
		t.Fatal("cannot load envkit root CA")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: root, ServerName: "prototype.test"}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	for _, url := range []string{fmt.Sprintf("http://127.0.0.1:%d/", httpPort), fmt.Sprintf("https://127.0.0.1:%d/", httpsPort)} {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Host = "prototype.test"
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != 200 || string(body) != "envkit-php" {
			t.Fatalf("%s: %s %q (%v)", url, response.Status, body, err)
		}
	}
	must("group", "down", "prototype")
}

func freePort(t *testing.T) int {
	t.Helper()
	socket, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	return socket.Addr().(*net.TCPAddr).Port
}
