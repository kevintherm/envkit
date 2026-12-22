package startup

import (
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

func TestSystemdDevelopmentUnit(t *testing.T) {
	s := Systemd{Paths: paths.Layout{Root: "/state/env % kit"}, Executable: "/bin/envkit"}
	data, err := s.render(domain.BootOptions{Domain: "app.test", EnvFile: "/projects/app/.env", WaitPort: 3306, Firewalld: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{
		`Environment="ENVKIT_HOME=/state/env %% kit"`, `EnvironmentFile="/projects/app/.env"`,
		`ExecStartPre="/bin/envkit" boot-check-port 3306`, `ExecStart="/bin/envkit" dev app.test`,
		"ExecStartPre=/usr/bin/systemctl is-active --quiet firewalld.service", "WantedBy=default.target",
	} {
		if !strings.Contains(string(data), value) {
			t.Errorf("unit missing %q", value)
		}
	}
}

func TestBootUnitNameUsesTheSiteHostname(t *testing.T) {
	for _, name := range []string{"app.test", "app.localhost", "dev.example.net"} {
		got, err := bootUnitName(name)
		if err != nil || got != "envkit-site-"+name+".service" {
			t.Errorf("unit for %q = %q, %v", name, got, err)
		}
	}
	if _, err := bootUnitName("dev.example.net/path"); err == nil {
		t.Error("accepted an invalid hostname as a unit name")
	}
}
