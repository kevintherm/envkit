// Package rustfs runs a single-volume RustFS server on loopback with its
// console enabled on a second port.
package rustfs

import (
	"fmt"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// RustFS defaults to 9000/9001 like MinIO. devkit moves it to 9100/9101 so
// both object stores can run at once. Credentials stay rustfsadmin/rustfsadmin.
const (
	apiPort     = 9100
	consolePort = 9101
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "rustfs", DefaultPort: apiPort, Ports: map[string]uint16{"console": consolePort},
		Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	console := in.Ports["console"]
	if console == 0 || console == in.Port {
		return domain.ServicePlan{}, fmt.Errorf("rustfs needs distinct API and console ports")
	}
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["rustfs"], Marker: in.Paths.Data, Args: []string{
			"server",
			"--address", fmt.Sprintf("127.0.0.1:%d", in.Port),
			"--console-enable", "--console-address", fmt.Sprintf("127.0.0.1:%d", console),
			in.Paths.Data,
		}, Env: map[string]string{"HOME": in.Paths.Server}},
		Port:       domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		ExtraPorts: []domain.PortSpec{{Network: "tcp4", Host: "127.0.0.1", Port: console}},
		ReadyPath:  "/health/ready",
		Stop:       domain.Terminate,
		Dirs:       []string{in.Paths.Server, in.Paths.Data},
	}, nil
}
