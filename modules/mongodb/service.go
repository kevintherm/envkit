package mongodb

import (
	"fmt"
	"path/filepath"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "mongod", DefaultPort: 27018, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	config := filepath.Join(p.Server, "mongod.yaml")
	data := fmt.Sprintf(`%sstorage:
  dbPath: %q
net:
  bindIp: 127.0.0.1
  port: %d
  unixDomainSocket:
    enabled: false
processManagement:
  fork: false
`, domain.ManagedHeader, p.Data, in.Port)
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["mongod"], Marker: config, Args: []string{"--config", config}},
		Stop:    domain.Terminate, Port: domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs: []string{p.Server, p.Data}, Files: []domain.ManagedFile{{Path: config, Data: []byte(data)}},
	}, nil
}
