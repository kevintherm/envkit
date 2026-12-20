package pureftpd

import (
	"slices"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

const hash = "$argon2id$v=19$m=65536,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA"

func input() domain.ServiceInput {
	return domain.ServiceInput{ID: "pure-ftpd", Port: 2121,
		Paths: domain.ServicePaths{Server: "/state/server/pure-ftpd", PID: "/state/run/pure-ftpd.native.pid"},
		Install: domain.Install{Root: "/opt/pure-ftpd", Bins: map[string]string{
			"pure-ftpd": "/opt/pure-ftpd/sbin/pure-ftpd", "pure-pw": "/opt/pure-ftpd/bin/pure-pw"}},
		FTPAccounts: []domain.FTPAccount{{User: "alice", Dir: "/srv/alice", Hash: hash, UID: 501, GID: 20}}}
}

func TestPlanRunsAsRootWithVirtualUsers(t *testing.T) {
	plan, err := Service().Plan(input())
	if err != nil {
		t.Fatal(err)
	}
	conf, passwd := string(plan.Files[0].Data), string(plan.Files[1].Data)
	for _, want := range []string{"Bind 127.0.0.1,2121", "Daemonize yes", "PIDFile /state/run/pure-ftpd.native.pid",
		"PureDB /state/server/pure-ftpd/pureftpd.pdb", "ChrootEveryone yes", "NoAnonymous yes", "PassivePortRange 40100 40199"} {
		if !strings.Contains(conf, want+"\n") {
			t.Errorf("config missing %q:\n%s", want, conf)
		}
	}
	if want := "alice:" + hash + ":501:20::/srv/alice/./::::::::::::\n"; !strings.HasSuffix(passwd, want) ||
		!strings.HasPrefix(passwd, domain.ManagedHeader) {
		t.Errorf("passwd = %q", passwd)
	}
	e := plan.Process.Elevation
	if e == nil || e.PIDFile != "/state/run/pure-ftpd.native.pid" || e.Reason == "" || plan.Process.Args[0] != plan.Process.Marker {
		t.Fatalf("process = %+v", plan.Process)
	}
	mkdb := plan.Commands[0]
	if mkdb.Bin != "/opt/pure-ftpd/bin/pure-pw" || !slices.Equal(mkdb.Args,
		[]string{"mkdb", "/state/server/pure-ftpd/pureftpd.pdb", "-f", "/state/server/pure-ftpd/pureftpd.passwd"}) {
		t.Fatalf("command = %+v", mkdb)
	}
}

func TestPlanRejectsUnsafeInput(t *testing.T) {
	in := input()
	delete(in.Install.Bins, "pure-pw")
	if _, err := Service().Plan(in); err == nil {
		t.Error("planned without pure-pw")
	}
	in = input()
	in.Paths.Server = "/state with space/server"
	if _, err := Service().Plan(in); err == nil {
		t.Error("accepted a path with spaces")
	}
	in = input()
	in.FTPAccounts[0].UID = 0
	if _, err := Service().Plan(in); err == nil {
		t.Error("accepted a root account")
	}
}
