package cloudflaretunnel

import (
	"slices"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestTokenStaysOutOfArguments(t *testing.T) {
	in := domain.ServiceInput{ID: "cloudflare-tunnel", Port: 15081, Env: map[string]string{"TUNNEL_TOKEN": "secret"},
		Paths: domain.ServicePaths{Run: "/state/run"}, Install: domain.Install{Bins: map[string]string{"cloudflared": "/bin/cloudflared"}}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(plan.Process.Args, " "), "secret") || plan.Process.Env["TUNNEL_TOKEN"] != "secret" {
		t.Fatalf("token placement wrong: %+v", plan.Process)
	}
	if !slices.Contains(plan.Process.Args, plan.Process.Marker) || plan.Port.Host != "127.0.0.1" {
		t.Fatalf("plan = %+v", plan)
	}
	in.Env = nil
	if _, err := Service().Plan(in); err == nil {
		t.Fatal("planned without a provisioned token")
	}
}
