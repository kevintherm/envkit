package redis

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "redis-server", DefaultPort: 6379, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	cfg := filepath.Join(p.Server, "redis.conf")
	if strings.ContainsAny(p.Data+p.PID, "\r\n\x00") {
		return domain.ServicePlan{}, fmt.Errorf("unsupported Redis state path")
	}
	data := fmt.Sprintf(`%sbind 127.0.0.1
port %d
protected-mode yes
daemonize no
supervised no
set-proc-title no
pidfile %s
dir %s
logfile ""
`, domain.ManagedHeader, in.Port, strconv.Quote(p.PID), strconv.Quote(p.Data))
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["redis-server"], Marker: cfg, Args: []string{cfg}},
		Stop:    domain.Terminate,
		Port:    domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs:    []string{p.Server, p.Data}, NativeFiles: []string{p.PID},
		Files: []domain.ManagedFile{{Path: cfg, Data: []byte(data)}},
	}, nil
}
