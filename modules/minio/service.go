// Package minio runs a single-drive MinIO server on loopback with its
// console on a second port.
package minio

import (
	"fmt"
	"path/filepath"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// MinIO's own defaults. Root credentials stay at minioadmin/minioadmin, as in
// FlyEnv; both listeners are loopback only.
const (
	apiPort     = 9000
	consolePort = 9001
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "minio", DefaultPort: apiPort, Ports: map[string]uint16{"console": consolePort},
		Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	console := in.Ports["console"]
	if console == 0 || console == in.Port {
		return domain.ServicePlan{}, fmt.Errorf("minio needs distinct API and console ports")
	}
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["minio"], Marker: in.Paths.Data, Args: []string{
			"server", in.Paths.Data,
			"--address", fmt.Sprintf("127.0.0.1:%d", in.Port),
			"--console-address", fmt.Sprintf("127.0.0.1:%d", console),
			"--certs-dir", filepath.Join(in.Paths.Server, "certs"),
		},
			// MinIO keeps state in ~/.minio; HOME keeps it under devkit state.
			Env: map[string]string{"HOME": in.Paths.Server}},
		Port:       domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		ExtraPorts: []domain.PortSpec{{Network: "tcp4", Host: "127.0.0.1", Port: console}},
		ReadyPath:  "/minio/health/ready",
		Stop:       domain.Terminate,
		Dirs:       []string{in.Paths.Server, in.Paths.Data},
	}, nil
}
