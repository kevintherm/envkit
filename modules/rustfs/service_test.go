package rustfs

import (
	"slices"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestPlanBindsLoopbackPorts(t *testing.T) {
	in := domain.ServiceInput{ID: "rustfs", Port: 19100, Ports: map[string]uint16{"console": 19101},
		Paths:   domain.ServicePaths{Server: "/state/server/rustfs", Data: "/state/data/rustfs/1.1"},
		Install: domain.Install{Bins: map[string]string{"rustfs": "/bin/rustfs"}}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--console-address", "127.0.0.1:19101", "/state/data/rustfs/1.1"} {
		if !slices.Contains(plan.Process.Args, want) {
			t.Errorf("args %q missing %q", plan.Process.Args, want)
		}
	}
	if plan.Port.Port != 19100 || plan.Port.Host != "127.0.0.1" || plan.ReadyPath == "" ||
		len(plan.ExtraPorts) != 1 || plan.ExtraPorts[0].Port != 19101 {
		t.Fatalf("plan = %+v", plan)
	}
	in.Ports["console"] = 19100
	if _, err := Service().Plan(in); err == nil {
		t.Fatal("accepted identical ports")
	}
}
