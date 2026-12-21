package caddy

import (
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestPlanKeepsCaddyListenersAndStateLocal(t *testing.T) {
	spec := Service()
	plan, err := spec.Plan(domain.ServiceInput{
		ID: "caddy", Port: spec.DefaultPort, TLSPort: spec.TLSPort,
		Paths:   domain.ServicePaths{Server: "/scratch/server/caddy", WWW: "/scratch/www"},
		Install: domain.Install{Bins: map[string]string{"caddy": "/opt/caddy"}},
		Sites: []domain.SiteBinding{{Site: domain.Site{Domain: "example.test", DocumentRoot: "/project/public", PHP: "8.3", TLS: true},
			Socket: "/scratch/run/php-8.3.sock", PEM: "/scratch/ca/example.pem"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	config := string(plan.Files[0].Data)
	for _, expected := range []string{"admin off", "auto_https off", "persist_config off", "bind 127.0.0.1", "php_fastcgi", "example.pem"} {
		if !strings.Contains(config, expected) {
			t.Errorf("Caddyfile missing %q", expected)
		}
	}
	if len(plan.ExtraPorts) != 1 || plan.ExtraPorts[0].Port != spec.TLSPort || plan.Process.Env["XDG_DATA_HOME"] == "" {
		t.Fatalf("incomplete isolation: %+v", plan)
	}
}
