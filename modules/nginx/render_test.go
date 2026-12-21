package nginx

import (
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestPlanKeepsNginxWritesUnderEnvkitHome(t *testing.T) {
	plan, err := Plan(domain.ServiceInput{
		ID: "nginx", Port: 18080,
		Install: domain.Install{Bins: map[string]string{"nginx": "/FlyEnv/app/nginx"}},
		Paths:   domain.ServicePaths{Server: "/scratch kit/server/nginx", Run: "/scratch kit/run", WWW: "/scratch kit/www/default"},
	})
	if err != nil {
		t.Fatal(err)
	}
	config := strings.Join(strings.Fields(string(plan.Files[0].Data)), " ")
	for _, fragment := range []string{
		"daemon off;", "listen 127.0.0.1:18080;",
		"text/css css;", "text/javascript js mjs;",
		"location = /ready { return 200; }",
		`root "/scratch kit/www/default";`, `pid "/scratch kit/run/nginx-native.pid";`,
		`proxy_temp_path "/scratch kit/server/nginx/tmp/proxy";`,
	} {
		if !strings.Contains(config, fragment) {
			t.Errorf("config missing %q", fragment)
		}
	}
	if plan.Socket != "/scratch kit/run/nginx.sock" || plan.ReadyPath != "/ready" {
		t.Fatalf("unexpected readiness socket %q or path %q", plan.Socket, plan.ReadyPath)
	}
	if plan.Process.Marker != plan.Files[0].Path || plan.Process.Bin != "/FlyEnv/app/nginx" {
		t.Fatalf("unexpected process plan: %+v", plan.Process)
	}
}
