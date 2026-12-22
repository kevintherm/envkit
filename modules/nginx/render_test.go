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
	if plan.Socket != "/scratch kit/run/nginx.sock" || !strings.HasPrefix(plan.ReadyPath, "/ready/") ||
		!strings.Contains(config, "location = "+plan.ReadyPath+" { return 200; }") {
		t.Fatalf("unexpected readiness socket %q or path %q", plan.Socket, plan.ReadyPath)
	}
	if plan.Process.Marker != plan.Files[0].Path || plan.Process.Bin != "/FlyEnv/app/nginx" {
		t.Fatalf("unexpected process plan: %+v", plan.Process)
	}
}

func TestDevSiteRoutesAPIAndVite(t *testing.T) {
	site := domain.Site{Domain: "app.test", TLS: true, Dev: &domain.DevProject{
		Frontend: "/src/web", Backend: "/src/api", Package: ".", FrontendPort: 15173, BackendPort: 13001,
	}}
	config, tls, err := vhosts([]domain.SiteBinding{{Site: site, PEM: "/envkit/ca/app.pem"}}, 18080, 18443)
	if err != nil || !tls {
		t.Fatalf("vhosts: TLS %t, error %v", tls, err)
	}
	for _, fragment := range []string{
		"server_name app.test;", "listen 127.0.0.1:18443 ssl;",
		"location = /api {", "location ^~ /api/ {", "proxy_pass http://127.0.0.1:13001;",
		"location / {", "proxy_pass http://127.0.0.1:15173;", "proxy_set_header Host $http_host;",
		"proxy_set_header Upgrade $http_upgrade;", "proxy_set_header Connection $envkit_upgrade;",
	} {
		if !strings.Contains(config, fragment) {
			t.Errorf("config missing %q", fragment)
		}
	}
	if strings.Contains(config, "root ") {
		t.Error("development site exposes a document root")
	}
	if !strings.Contains(config, "client_max_body_size 0;") {
		t.Error("development site keeps nginx's 1 MB upload limit")
	}
	if strings.Contains(config, "return 308") {
		t.Error("development site redirects without opting in")
	}
}

func TestDevSiteRedirectsHTTPToPortlessHTTPS(t *testing.T) {
	site := domain.Site{Domain: "app.test", TLS: true, Dev: &domain.DevProject{
		Frontend: "/src/web", Backend: "/src/api", Package: ".", FrontendPort: 15173, BackendPort: 13001,
		RedirectHTTPS: true,
	}}
	config, _, err := vhosts([]domain.SiteBinding{{Site: site, PEM: "/envkit/ca/app.pem"}}, 18080, 18443)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(config, "if ($scheme = http) { return 308 https://app.test$request_uri; }") {
		t.Errorf("missing HTTP-only redirect to the portless site URL:\n%s", config)
	}
}

func TestDevSiteRoutesExtraBackendPaths(t *testing.T) {
	site := domain.Site{Domain: "app.test", TLS: true, Dev: &domain.DevProject{
		Frontend: "/src/web", Backend: "/src/api", Package: ".", FrontendPort: 15173, BackendPort: 13001,
		BackendPaths: []string{"/api", "/storage", "/storage-upload"},
	}}
	config, _, err := vhosts([]domain.SiteBinding{{Site: site, PEM: "/envkit/ca/app.pem"}}, 18080, 18443)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{"location = /api {", "location = /storage {", "location ^~ /storage/ {", "location = /storage-upload {"} {
		if !strings.Contains(config, fragment) {
			t.Errorf("config missing %q", fragment)
		}
	}
	if strings.Contains(config, "location ^~ /storage {") {
		t.Error("/storage prefix would also capture /storage-upload and /storagefoo")
	}
}
