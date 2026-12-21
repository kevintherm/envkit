// Package cloudflaretunnel runs cloudflared for a tunnel that the tunnel use
// case provisioned. The run token arrives through the environment only.
package cloudflaretunnel

import (
	"fmt"
	"path/filepath"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

// metricsPort serves cloudflared's /ready endpoint on loopback; it doubles
// as the readiness probe.
const metricsPort = 15081

func Service() *boundary.Service {
	return &boundary.Service{Binary: "cloudflared", DefaultPort: metricsPort, Stop: domain.Interrupt, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	if in.Env["TUNNEL_TOKEN"] == "" {
		return domain.ServicePlan{}, fmt.Errorf("cloudflare-tunnel was not provisioned")
	}
	// The pid file path is the ownership marker: it sits under ENVKIT_HOME and
	// is unique to this instance.
	pidfile := filepath.Join(in.Paths.Run, string(in.ID)+".cloudflared.pid")
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["cloudflared"], Marker: pidfile, Env: in.Env,
			Args: []string{"tunnel", "--no-autoupdate", "--metrics", fmt.Sprintf("127.0.0.1:%d", in.Port),
				"--pidfile", pidfile, "--grace-period", "5s", "run"}},
		// /ready answers 503 until an edge connection registers, so a bad
		// tunnel fails the start instead of looking healthy.
		Port: domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port}, ReadyPath: "/ready",
		Stop: domain.Interrupt,
	}, nil
}
