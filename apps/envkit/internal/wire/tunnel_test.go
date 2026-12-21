//go:build integration

package wire

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestP4TunnelLifecycle uses a fake Cloudflare API. cloudflared reaches the
// real edge with an unregistered tunnel, so /ready stays 503 and envkit must
// report the start as failed and stop the process.
func TestP4TunnelLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	scratch := t.TempDir()
	state := filepath.Join(scratch, "state")
	t.Setenv("ENVKIT_HOME", state)
	t.Setenv("ENVKIT_SECRET_STORE", "file")
	if got, err := func() (int, error) {
		inv, _, _, _ := Build()
		r, err := inv.Installed(ctx, "cloudflared")
		return len(r), err
	}(); err != nil || got == 0 {
		t.Skipf("cloudflared unavailable (%v)", err)
	}
	const apiToken, tunnelID = "api-secret-123", "11111111-2222-3333-4444-555555555555"
	account := strings.Repeat("a", 32)
	runToken := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf(`{"a":%q,"t":%q,"s":%q}`, account, tunnelID,
		base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))))
	var mu sync.Mutex
	var calls []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
		mu.Unlock()
		switch {
		case r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/cfd_tunnel"), r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/dns_records"):
			fmt.Fprint(w, `{"success":true,"result":[]}`)
		case r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/cfd_tunnel"):
			fmt.Fprintf(w, `{"success":true,"result":{"id":%q,"token":%q}}`, tunnelID, runToken)
		case r.URL.Path == "/zones":
			fmt.Fprint(w, `{"success":true,"result":[{"id":"zone1","name":"example.com"}],"result_info":{"total_pages":1}}`)
		default:
			fmt.Fprint(w, `{"success":true,"result":{}}`)
		}
	}))
	defer api.Close()
	t.Setenv("ENVKIT_CLOUDFLARE_API", api.URL)
	bin := filepath.Join(scratch, "envkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/envkit").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	run := func(stdin string, args ...string) (string, error) {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, args := range [][]string{{"tunnel", "account", account}, {"tunnel", "token", "set"},
		{"tunnel", "route", "add", "app.example.com", "http://127.0.0.1:8080", "--host-header", "app.test"},
		{"config", "set", "cloudflare-tunnel.ports.main", fmt.Sprint(freePort(t))}} {
		if out, err := run(apiToken+"\n", args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	out, err := run("", "start", "cloudflare-tunnel")
	if err == nil || !strings.Contains(out, "/ready") {
		t.Fatalf("start with an unregistered tunnel: err=%v\n%s", err, out)
	}
	mu.Lock()
	joined := strings.Join(calls, "\n")
	mu.Unlock()
	for _, want := range []string{"POST /accounts/" + account + "/cfd_tunnel", `"content":"` + tunnelID + `.cfargotunnel.com"`,
		`"httpHostHeader":"app.test"`, `"service":"http_status:404"`} {
		if !strings.Contains(joined, want) {
			t.Errorf("API calls missing %q:\n%s", want, joined)
		}
	}
	if status, _ := run("", "status", "cloudflare-tunnel"); strings.Contains(status, "running") {
		t.Fatalf("failed start left cloudflared running:\n%s", status)
	}
	for _, file := range []string{filepath.Join(state, "config.json"), filepath.Join(state, "logs", "cloudflare-tunnel.log")} {
		data, err := os.ReadFile(file)
		if err != nil || strings.Contains(string(data), apiToken) || strings.Contains(string(data), runToken) {
			t.Errorf("%s leaks a token or is unreadable: %v", file, err)
		}
	}
}
