package domain

import "testing"

func TestDevSiteValidation(t *testing.T) {
	project := DevProject{Frontend: "/src/web", Backend: "/src/api", Package: "./cmd/api", FrontendPort: 15173, BackendPort: 13001}
	valid := Site{Domain: "app.test", TLS: true, Dev: &project}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid dev site rejected: %v", err)
	}
	cases := map[string]func(*Site, *DevProject){
		"plain HTTP":        func(s *Site, _ *DevProject) { s.TLS = false },
		"non-.test domain":  func(s *Site, _ *DevProject) { s.Domain = "app.local" },
		"apache":            func(s *Site, _ *DevProject) { s.Server = "apache" },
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
