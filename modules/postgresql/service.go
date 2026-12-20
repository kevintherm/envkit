package postgresql

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{MajorData: true, Binary: "postgres", DefaultPort: 5432, Stop: domain.Interrupt, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	for _, path := range []string{p.PID, p.Run, p.Data} {
		if strings.ContainsAny(path, "\r\n\x00") {
			return domain.ServicePlan{}, fmt.Errorf("unsupported PostgreSQL path %q", path)
		}
	}
	cfg := filepath.Join(p.Server, "postgresql.conf")
	initDir := filepath.Join(p.Server, "init", in.Install.Version.MajorMinor())
	password := filepath.Join(initDir, "password")
	data := fmt.Sprintf(`%slisten_addresses = '127.0.0.1'
port = %d
unix_socket_directories = '%s'
unix_socket_permissions = 0700
hba_file = '%s'
ident_file = '%s'
`, domain.ManagedHeader, in.Port, quote(p.Run), quote(filepath.Join(p.Data, "pg_hba.conf")),
		quote(filepath.Join(p.Data, "pg_ident.conf")))
	bin := in.Install.Bins["postgres"]
	init := in.Install.Bins["initdb"]
	if init == "" {
		return domain.ServicePlan{}, fmt.Errorf("PostgreSQL %s is missing initdb", in.Install.Version)
	}
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: bin, Marker: p.Data,
			Args: []string{"-D", p.Data, "-c", "config_file=" + cfg}},
		Stop:        domain.Interrupt,
		Port:        domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs:        []string{p.Server, p.Data, initDir},
		Files:       []domain.ManagedFile{{Path: cfg, Data: []byte(data)}},
		NativeFiles: []string{filepath.Join(p.Data, "postmaster.pid"), filepath.Join(p.Run, fmt.Sprintf(".s.PGSQL.%d.lock", in.Port))},
		Init: &domain.Initialization{
			Bin: init, Args: []string{"-D", p.Data, "--auth-local=peer", "--auth-host=scram-sha-256", "--pwfile=" + password, "--locale=C", "--encoding=UTF8"},
			Data: p.Data, Log: filepath.Join(initDir, "initialize.log"), Password: password,
		},
	}, nil
}

func quote(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	return strings.ReplaceAll(value, "'", "''")
}
