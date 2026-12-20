package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolsAreAnnotated(t *testing.T) {
	ctx := context.Background()
	serverSide, clientSide := sdk.NewInMemoryTransports()
	server := New(Deps{}, "test")
	if _, err := server.Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := sdk.NewClient(&sdk.Implementation{Name: "test"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]*sdk.Tool{}
	for _, tool := range tools.Tools {
		byName[tool.Name] = tool
	}
	for _, name := range []string{"modules", "status", "sites", "podman_images", "ftp_users"} {
		if tool := byName[name]; tool == nil || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is missing or not read-only", name)
		}
	}
	for name, destructive := range map[string]bool{"service_start": false, "service_stop": true, "site_remove": true, "config_set": false} {
		tool := byName[name]
		if tool == nil || tool.Annotations.ReadOnlyHint || tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint != destructive {
			t.Errorf("%s annotations wrong", name)
		}
	}
	// Removal of machines, containers and images stays CLI-only.
	for name := range byName {
		if strings.Contains(name, "rm") || strings.Contains(name, "remove") && name != "site_remove" {
			t.Errorf("unexpected removal tool %s", name)
		}
	}
	result, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "service_start", Arguments: map[string]any{"targets": []string{}}})
	if err != nil || !result.IsError {
		t.Fatalf("empty targets were accepted: %+v, %v", result, err)
	}
}

func TestRequireToken(t *testing.T) {
	token := strings.Repeat("t", 40)
	h := RequireToken(token, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	for header, want := range map[string]int{"": 401, "Bearer wrong": 401, "Basic " + token: 401, "Bearer " + token: http.StatusTeapot} {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("Authorization %q: %d, want %d", header, rec.Code, want)
		}
	}
}

func TestServeHTTPRefusesNonLoopback(t *testing.T) {
	token := strings.Repeat("t", 40)
	for _, addr := range []string{"0.0.0.0:7692", "192.168.1.2:7692", ":7692"} {
		if err := ServeHTTP(context.Background(), New(Deps{}, "test"), addr, token); err == nil {
			t.Errorf("listened on %s", addr)
		}
	}
	if err := ServeHTTP(context.Background(), New(Deps{}, "test"), "127.0.0.1:0", "short"); err == nil {
		t.Error("accepted a short token")
	}
}
