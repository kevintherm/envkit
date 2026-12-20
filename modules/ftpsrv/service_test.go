package ftpsrv

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestPlanWritesWorkerConfig(t *testing.T) {
	account := domain.FTPAccount{User: "alice", Dir: "/srv/alice", UID: 501, GID: 20,
		Hash: "$argon2id$v=19$m=65536,t=2,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA"}
	in := domain.ServiceInput{ID: "ftp-srv", Port: 2122, Paths: domain.ServicePaths{Server: "/state/server/ftp-srv"},
		Install: domain.Install{Bins: map[string]string{"devkit": "/bin/devkit"}}, FTPAccounts: []domain.FTPAccount{account}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Process.Args[0] != WorkerCommand || plan.Process.Args[1] != plan.Process.Marker || plan.Port.Port != 2122 {
		t.Fatalf("plan = %+v", plan)
	}
	raw, ok := strings.CutPrefix(string(plan.Files[0].Data), domain.ManagedHeader)
	var cfg domain.FTPServerConfig
	if err := json.Unmarshal([]byte(raw), &cfg); !ok || err != nil || cfg.Port != 2122 || cfg.PassiveStart != passiveStart ||
		len(cfg.Accounts) != 1 || cfg.Accounts[0] != account {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
	in.FTPAccounts[0].Dir = "relative"
	if _, err := Service().Plan(in); err == nil {
		t.Fatal("accepted an invalid account")
	}
}
