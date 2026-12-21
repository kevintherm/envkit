package mysql

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "mysqld", DefaultPort: 3306, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	cfg := filepath.Join(p.Server, "my.cnf")
	temp := filepath.Join(p.Server, "tmp")
	initDir := filepath.Join(p.Server, "init", in.Install.Version.MajorMinor())
	initLog := filepath.Join(initDir, "initialize.log")
	for _, path := range []string{p.PID, p.Data, temp, p.Socket, in.Install.Root} {
		if strings.ContainsAny(path, "\r\n\x00\\\"") {
			return domain.ServicePlan{}, fmt.Errorf("unsupported MySQL path %q", path)
		}
	}
	data := fmt.Sprintf(`%s[mysqld]
basedir=%s
datadir=%s
tmpdir=%s
bind-address=127.0.0.1
port=%d
socket=%s
pid-file=%s
mysqlx=OFF
local-infile=OFF
`, domain.ManagedHeader, strconv.Quote(in.Install.Root), strconv.Quote(p.Data), strconv.Quote(temp),
		in.Port, strconv.Quote(p.Socket), strconv.Quote(p.PID))
	bin := in.Install.Bins["mysqld"]
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: bin, Marker: cfg, Args: []string{"--defaults-file=" + cfg}},
		Stop:    domain.Terminate, Socket: p.Socket,
		Port:        domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs:        []string{p.Server, p.Data, temp, initDir},
		Files:       []domain.ManagedFile{{Path: cfg, Data: []byte(data)}},
		NativeFiles: []string{p.PID, filepath.Join(p.Run, "mysql.sock.lock")},
		Init: &domain.Initialization{
			Bin: bin, Args: []string{"--no-defaults", "--initialize", "--basedir=" + in.Install.Root, "--datadir=" + p.Data, "--tmpdir=" + temp},
			Data: p.Data, Log: initLog,
		},
	}, nil
}
