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

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestP6PodmanAndMCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
	defer cancel()
	scratch, err := os.MkdirTemp("", "dk-p6-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(scratch)
	bin := filepath.Join(scratch, "envkit")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/envkit").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	// podman writes ~/.config/containers even to list machines: keep it in
	// scratch. Set after the build, which needs the real module cache.
	if err := os.Mkdir(filepath.Join(scratch, "home"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Join(scratch, "home"))
	t.Setenv("ENVKIT_HOME", filepath.Join(scratch, "state"))
	t.Setenv("ENVKIT_SECRET_STORE", "file")
	run := func(args ...string) (string, int) {
		out, err := exec.CommandContext(ctx, bin, args...).CombinedOutput()
		code := 0
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		}
		return strings.TrimSpace(string(out)), code
	}
	inventory, _, _, _ := Build()
	has := func(name string) bool { got, err := inventory.Installed(ctx, name); return err == nil && len(got) > 0 }

	t.Run("podman", func(t *testing.T) {
		if !has("podman") {
			t.Skip("podman binary unavailable")
		}
		if out, code := run("podman", "machine", "list", "--json"); code != 0 || out != "[]" {
			t.Fatalf("machine list = %d %q", code, out)
		}
		if out, code := run("podman", "images"); code != 1 || !strings.Contains(out, "Cannot connect to Podman") {
			t.Fatalf("images without a machine = %d %q", code, out)
		}
		if _, code := run("podman", "machine", "rm", "dev"); code != 2 {
			t.Fatalf("machine rm without --yes exited %d", code)
		}
	})

	site := filepath.Join(scratch, "site")
	if err := os.MkdirAll(site, 0700); err != nil {
		t.Fatal(err)
	}
	t.Run("stdio", func(t *testing.T) {
		session := connect(t, ctx, &sdk.CommandTransport{Command: exec.Command(bin, "mcp", "serve")})
		call := func(name string, args map[string]any) (string, bool) {
			t.Helper()
			res, err := session.CallTool(ctx, &sdk.CallToolParams{Name: name, Arguments: args})
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			var text []string
			for _, c := range res.Content {
				text = append(text, c.(*sdk.TextContent).Text)
			}
			return strings.Join(text, "\n"), res.IsError
		}
		if out, isErr := call("modules", nil); isErr || !strings.Contains(out, `"name": "podman"`) {
			t.Fatalf("modules = %s", out)
		}
		if out, isErr := call("site_add", map[string]any{"domain": "MCP.test", "document_root": site}); isErr {
			t.Fatalf("site_add: %s", out)
		}
		if out, _ := call("sites", nil); !strings.Contains(out, `"mcp.test"`) {
			t.Fatalf("sites = %s", out)
		}
		if out, isErr := call("config_get", map[string]any{"key": "nope.port"}); !isErr {
			t.Fatalf("unknown module config read succeeded: %s", out)
		}
		if has("redis") {
			port := freePort(t)
			out, isErr := call("service_start", map[string]any{"targets": []string{"redis"}, "port": port})
			if isErr || !strings.Contains(out, `"ok"`) {
				t.Fatalf("service_start redis: %s", out)
			}
			if out, _ := call("status", map[string]any{"module": "redis"}); !strings.Contains(out, `"running"`) {
				t.Errorf("status after start = %s", out)
			}
			if out, isErr := call("service_stop", map[string]any{"targets": []string{"redis"}}); isErr {
				t.Fatalf("service_stop redis: %s", out)
			}
			t.Log("redis started and stopped over MCP")
		}
		if has("pure-ftpd") && exec.Command("/usr/bin/sudo", "-n", "true").Run() != nil {
			start := time.Now()
			out, isErr := call("service_start", map[string]any{"targets": []string{"pure-ftpd"}, "port": freePort(t)})
			if !isErr || !strings.Contains(out, "can't ask for a password") || time.Since(start) > 20*time.Second {
				t.Fatalf("privileged start over MCP = %s", out)
			}
			t.Logf("pure-ftpd over MCP failed fast without a prompt:\n%s", out)
		}
	})

	t.Run("http", func(t *testing.T) {
		token, code := run("mcp", "token")
		if code != 0 || len(token) < 32 {
			t.Fatalf("mcp token = %d %q", code, token)
		}
		if again, _ := run("mcp", "token"); again != token {
			t.Fatal("token changed without --rotate")
		}
		addr := fmt.Sprintf("127.0.0.1:%d", freePort(t))
		server := exec.Command(bin, "mcp", "serve", "--http", "--addr", addr)
		if err := server.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = server.Process.Kill(); _ = server.Wait() }()
		var resp *http.Response
		for range 50 {
			if resp, err = http.Post("http://"+addr+"/", "application/json", strings.NewReader("{}")); err == nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if err != nil || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("unauthenticated request = %v, %v", resp, err)
		}
		resp.Body.Close()
		client := &http.Client{Transport: bearer{token}}
		session := connect(t, ctx, &sdk.StreamableClientTransport{Endpoint: "http://" + addr + "/", HTTPClient: client})
		if tools, err := session.ListTools(ctx, nil); err != nil || len(tools.Tools) < 10 {
			t.Fatalf("tools over HTTP = %v, %v", tools, err)
		}
	})
}

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func connect(t *testing.T, ctx context.Context, transport sdk.Transport) *sdk.ClientSession {
	t.Helper()
	session, err := sdk.NewClient(&sdk.Implementation{Name: "envkit-test"}, nil).Connect(ctx, transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}
