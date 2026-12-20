package usecase

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func newTunnel(t *testing.T, api *fakeCloudflare, routes ...domain.TunnelRoute) Tunnel {
	t.Helper()
	tun := Tunnel{Config: &memConfig{}, API: api, Secrets: memSecrets{}}
	ctx := context.Background()
	if err := tun.SetToken(ctx, "secret-token"); err != nil {
		t.Fatal(err)
	}
	if err := tun.SetAccount(ctx, strings.Repeat("a", 32)); err != nil {
		t.Fatal(err)
	}
	for _, r := range routes {
		if err := tun.AddRoute(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	return tun
}

func TestProvisionCreatesTunnelRecordsAndIngress(t *testing.T) {
	api := &fakeCloudflare{zones: []domain.Zone{{ID: "z1", Name: "example.com"}, {ID: "z2", Name: "dev.example.com"}}}
	tun := newTunnel(t, api,
		domain.TunnelRoute{Hostname: "app.dev.example.com", Service: "http://127.0.0.1:8080", HostHeader: "app.test"})
	env, err := tun.Provision(context.Background(), domain.ServiceInput{})
	if err != nil {
		t.Fatal(err)
	}
	if env["TUNNEL_TOKEN"] != "run-new" {
		t.Fatalf("env = %v", env)
	}
	want := []string{"create-tunnel " + tunnelName("secret-token"), "create z2 app.dev.example.com new.cfargotunnel.com"}
	if !slices.Equal(api.calls, want) || len(api.ingress) != 1 {
		t.Fatalf("calls = %v ingress = %v", api.calls, api.ingress)
	}
}

func TestProvisionRefusesForeignRecordsButKeepsOthers(t *testing.T) {
	name := tunnelName("secret-token")
	api := &fakeCloudflare{
		zones:   []domain.Zone{{ID: "z", Name: "example.com"}},
		tunnels: map[string]string{name: "t1"},
		records: map[string][]domain.DNSRecord{
			"www.example.com": {{ID: "r1", Type: "A", Content: "203.0.113.7"}},
			"old.example.com": {{ID: "r2", Type: "CNAME", Content: "other.cfargotunnel.com"}},
		},
	}
	tun := newTunnel(t, api,
		domain.TunnelRoute{Hostname: "www.example.com", Service: "http://127.0.0.1:8080"},
		domain.TunnelRoute{Hostname: "old.example.com", Service: "http://localhost:8080"})
	_, err := tun.Provision(context.Background(), domain.ServiceInput{})
	if err == nil || !strings.Contains(err.Error(), "completed: old.example.com") || !strings.Contains(err.Error(), "existing A record") {
		t.Fatalf("err = %v", err)
	}
	if !slices.Equal(api.calls, []string{"update z r2 old.example.com t1.cfargotunnel.com"}) || api.ingress != nil {
		t.Fatalf("calls = %v ingress = %v", api.calls, api.ingress)
	}
}

func TestRouteValidation(t *testing.T) {
	for _, r := range []domain.TunnelRoute{
		{Hostname: "a.example.com", Service: "http://192.168.1.5:80"},
		{Hostname: "a.example.com", Service: "ftp://127.0.0.1"},
		{Hostname: "bad host", Service: "http://127.0.0.1"},
		{Hostname: "a.example.com", Service: "http://127.0.0.1/path"},
	} {
		if r.Validate() == nil {
			t.Errorf("accepted %+v", r)
		}
	}
}

func TestLoopbackOrigins(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:8080", "https://localhost", "http://[::1]:443/", "http://127.1.2.3"} {
		if (domain.TunnelRoute{Hostname: "a.example.com", Service: ok}).Validate() != nil {
			t.Errorf("rejected %s", ok)
		}
	}
	for _, bad := range []string{"http://127.0.0.1:0", "http://127.0.0.1.evil.com", "http://localhost@evil.com", "http://127.0.0.01", "http://[::1]x"} {
		if (domain.TunnelRoute{Hostname: "a.example.com", Service: bad}).Validate() == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
