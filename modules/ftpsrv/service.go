// Package ftpsrv describes devkit's native FTP server, the Go replacement for
// FlyEnv's in-process ftp-srv. It serves the same accounts as pure-ftpd.
package ftpsrv

import (
	"encoding/json"
	"path/filepath"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// WorkerCommand is the hidden CLI subcommand that runs the server.
const WorkerCommand = "ftp-worker"

// FlyEnv used 21 and passive 49152-65535. devkit stays unprivileged and
// clear of pure-ftpd's defaults.
const (
	defaultPort  = 2122
	passiveStart = 40200
	passiveEnd   = 40299
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "devkit", DefaultPort: defaultPort, FTPAccounts: true, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	for _, account := range in.FTPAccounts {
		if err := account.Validate(); err != nil {
			return domain.ServicePlan{}, err
		}
	}
	config := filepath.Join(in.Paths.Server, "ftp.json")
	data, err := json.MarshalIndent(domain.FTPServerConfig{Port: in.Port, PassiveStart: passiveStart, PassiveEnd: passiveEnd,
		Accounts: append([]domain.FTPAccount{}, in.FTPAccounts...)}, "", "  ")
	if err != nil {
		return domain.ServicePlan{}, err
	}
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["devkit"], Marker: config, Args: []string{WorkerCommand, config}},
		Port:    domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Stop:    domain.Terminate,
		Files:   []domain.ManagedFile{{Path: config, Data: append([]byte(domain.ManagedHeader), data...)}},
	}, nil
}
