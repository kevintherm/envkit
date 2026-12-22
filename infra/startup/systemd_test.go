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
