// Package mailpit runs a loopback-only Mailpit inbox: an SMTP listener that
// accepts any login, and a web UI that is also the readiness probe.
package mailpit

import (
	"fmt"
	"path/filepath"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

// FlyEnv's defaults: UI 8025, SMTP 1025. POP3 needs an auth file, so it stays off.
const (
	uiPort   = 8025
	smtpPort = 1025
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "mailpit", DefaultPort: uiPort, Ports: map[string]uint16{"smtp": smtpPort},
		Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	smtp := in.Ports["smtp"]
	if smtp == 0 || smtp == in.Port {
		return domain.ServicePlan{}, fmt.Errorf("mailpit needs distinct UI and SMTP ports")
	}
	database := filepath.Join(in.Paths.Data, "mailpit.db")
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["mailpit"], Marker: database, Args: []string{
			"--database=" + database,
			"--listen", fmt.Sprintf("127.0.0.1:%d", in.Port),
			"--smtp", fmt.Sprintf("127.0.0.1:%d", smtp),
			// Framework defaults often send SMTP AUTH; the listener is loopback only.
			"--smtp-auth-accept-any", "--smtp-auth-allow-insecure",
			"--disable-version-check",
		}},
		Port:       domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		ExtraPorts: []domain.PortSpec{{Network: "tcp4", Host: "127.0.0.1", Port: smtp}},
		ReadyPath:  "/readyz",
		Stop:       domain.Terminate,
		Dirs:       []string{in.Paths.Data},
	}, nil
}
