package mariadb

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "mariadbd", DefaultPort: 3307, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	config := filepath.Join(p.Server, "mariadb.cnf")
	temp := filepath.Join(p.Server, "tmp")
	init := in.Install.Bins["mariadb-install-db"]
	if init == "" {
		return domain.ServicePlan{}, fmt.Errorf("MariaDB needs its matching mariadb-install-db executable")
	}
	for _, path := range []string{in.Install.Root, p.Data, p.PID, p.Socket, temp} {
		if strings.ContainsAny(path, "\r\n\x00\\\"") {
			return domain.ServicePlan{}, fmt.Errorf("unsupported MariaDB path %q", path)
		}
	}
	q := strconv.Quote
	data := fmt.Sprintf(`%s[mariadbd]
basedir=%s
datadir=%s
tmpdir=%s
socket=%s
pid-file=%s
bind-address=127.0.0.1
port=%d
local-infile=OFF
`, domain.ManagedHeader, q(in.Install.Root), q(p.Data), q(temp), q(p.Socket), q(p.PID), in.Port)
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["mariadbd"], Marker: config, Args: []string{"--defaults-file=" + config}},
		Stop:    domain.Terminate, Socket: p.Socket,
		Port: domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs: []string{p.Server, p.Data, temp}, NativeFiles: []string{p.PID},
		Files: []domain.ManagedFile{{Path: config, Data: []byte(data)}},
		Init: &domain.Initialization{Bin: init, Data: p.Data, Log: filepath.Join(p.Server, "initialize.log"), Args: []string{
			"--no-defaults", "--basedir=" + in.Install.Root, "--datadir=" + p.Data, "--tmpdir=" + temp,
			"--auth-root-authentication-method=socket", "--skip-test-db",
		}},
	}, nil
}
