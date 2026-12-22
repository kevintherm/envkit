package domain

import "testing"

func TestDevSiteValidation(t *testing.T) {
	project := DevProject{Frontend: "/src/web", Backend: "/src/api", Package: "./cmd/api", FrontendPort: 15173, BackendPort: 13001}
	valid := Site{Domain: "app.test", TLS: true, Dev: &project}
	for _, name := range []string{"app.test", "app.localhost", "dev.example.net"} {
		site := valid
		site.Domain = name
		if err := site.Validate(); err != nil {
			t.Errorf("valid dev site %s rejected: %v", name, err)
		}
	}
	cases := map[string]func(*Site, *DevProject){
		"plain HTTP":       func(s *Site, _ *DevProject) { s.TLS = false },
		"invalid hostname": func(s *Site, _ *DevProject) { s.Domain = "dev.example.net/path" },
		"extra proxy rule": func(s *Site, _ *DevProject) {
			s.Proxy = []ProxyRule{{Path: "/custom", Upstream: "http://localhost:9000"}}
		},
		"document root":     func(s *Site, _ *DevProject) { s.DocumentRoot = "/srv" },
		"PHP":               func(s *Site, _ *DevProject) { s.PHP = "8.3" },
		"relative frontend": func(_ *Site, p *DevProject) { p.Frontend = "web" },
		"flag-like package": func(_ *Site, p *DevProject) { p.Package = "-toolexec=x" },
		"privileged port":   func(_ *Site, p *DevProject) { p.BackendPort = 80 },
		"shared port":       func(_ *Site, p *DevProject) { p.BackendPort = p.FrontendPort },
	}
	for name, mutate := range cases {
		site, p := valid, project
		site.Dev = &p
		mutate(&site, &p)
		if site.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestDevBackendPaths(t *testing.T) {
	p := DevProject{Frontend: "/w", Backend: "/a", Package: ".", FrontendPort: 15173, BackendPort: 13001}
	if got := p.Routes(); len(got) != 1 || got[0] != "/api" {
		t.Fatalf("default routes = %v", got)
	}
	for in, want := range map[string]string{"storage/": "/storage", " /storage-upload ": "/storage-upload", "/api": "/api"} {
		if got := NormalizeBackendPath(in); got != want {
			t.Errorf("NormalizeBackendPath(%q) = %q, want %q", in, got, want)
		}
	}
	p.BackendPaths = []string{"/api", "/storage", "/storage-upload", "/v1/files"}
	if err := p.Validate(); err != nil {
		t.Fatalf("valid paths rejected: %v", err)
	}
	for _, bad := range []string{"/", "storage", "/a/../b", "/a//b", "/a b", "/a;b", "/a{b}", "/$x", "/api"} {
		q := p
		q.BackendPaths = []string{"/api", bad}
		if bad != "/api" {
			q.BackendPaths = []string{bad}
		}
		if q.Validate() == nil {
			t.Errorf("accepted backend paths %q", q.BackendPaths)
		}
	}
}
