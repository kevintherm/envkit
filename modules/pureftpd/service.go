// Package pureftpd runs Pure-FTPd for devkit's virtual FTP users. Stock
// builds call setgroups(2) at login, so the daemon has to start as root:
// devkit starts it through sudo and tracks the PID it writes.
package pureftpd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// FlyEnv binds 21 with passive ports 39000-40000. devkit stays off both so
// the two can run side by side.
const (
	defaultPort  = 2121
	passiveStart = 40100
	passiveEnd   = 40199
)

const reason = "devkit needs sudo to start pure-ftpd: it must run as root to switch to each FTP account's user."

func Service() *boundary.Service {
	return &boundary.Service{Binary: "pure-ftpd", DefaultPort: defaultPort, FTPAccounts: true, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	purePW := in.Install.Bins["pure-pw"]
	if purePW == "" {
		return domain.ServicePlan{}, fmt.Errorf("pure-pw not found next to pure-ftpd in %s", in.Install.Root)
	}
	config := filepath.Join(in.Paths.Server, "pure-ftpd.conf")
	passwd := filepath.Join(in.Paths.Server, "pureftpd.passwd")
	pdb := filepath.Join(in.Paths.Server, "pureftpd.pdb")
	// Pure-FTPd's config parser splits on whitespace.
	if strings.ContainsAny(in.Paths.Server+in.Paths.PID, " \t\r\n") {
		return domain.ServicePlan{}, fmt.Errorf("pure-ftpd cannot use a DEVKIT_HOME path with spaces")
	}
	var users strings.Builder
	users.WriteString(domain.ManagedHeader)
	for _, a := range in.FTPAccounts {
		if err := a.Validate(); err != nil {
			return domain.ServicePlan{}, err
		}
		// The "/./" suffix makes Dir the account's chroot.
		fmt.Fprintf(&users, "%s:%s:%d:%d::%s/./::::::::::::\n", a.User, a.Hash, a.UID, a.GID, a.Dir)
	}
	conf := fmt.Sprintf(`%sChrootEveryone yes
Daemonize yes
PIDFile %s
PureDB %s
Bind 127.0.0.1,%d
IPV4Only yes
PassivePortRange %d %d
NoAnonymous yes
UnixAuthentication no
PAMAuthentication no
MinUID %d
DontResolve yes
MaxClientsNumber 50
MaxClientsPerIP 8
MaxIdleTime 15
AllowUserFXP no
CreateHomeDir no
`, domain.ManagedHeader, in.Paths.PID, pdb, in.Port, passiveStart, passiveEnd, domain.FTPMinUID)
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["pure-ftpd"], Marker: config, Args: []string{config},
			Elevation: &domain.Elevation{Reason: reason, PIDFile: in.Paths.PID}},
		Port:        domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Stop:        domain.Terminate,
		Dirs:        []string{in.Paths.Server},
		NativeFiles: []string{in.Paths.PID, pdb},
		Files: []domain.ManagedFile{
			{Path: config, Data: []byte(conf)},
			{Path: passwd, Data: []byte(users.String())},
		},
		Commands: []domain.Command{{Bin: purePW, Args: []string{"mkdb", pdb, "-f", passwd}}},
	}, nil
}
