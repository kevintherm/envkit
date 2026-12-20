package minio

import (
	"slices"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestPlanBindsLoopbackPorts(t *testing.T) {
	in := domain.ServiceInput{ID: "minio", Port: 19000, Ports: map[string]uint16{"console": 19001},
		Paths:   domain.ServicePaths{Server: "/state/server/minio", Data: "/state/data/minio/2026"},
		Install: domain.Install{Bins: map[string]string{"minio": "/bin/minio"}}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/state/data/minio/2026", "--console-address", "127.0.0.1:19001"} {
		if !slices.Contains(plan.Process.Args, want) {
			t.Errorf("args %q missing %q", plan.Process.Args, want)
		}
	}
	if plan.Port.Port != 19000 || plan.Port.Host != "127.0.0.1" || plan.ReadyPath == "" ||
		len(plan.ExtraPorts) != 1 || plan.ExtraPorts[0].Port != 19001 {
		t.Fatalf("plan = %+v", plan)
	}
	in.Ports["console"] = 19000
	if _, err := Service().Plan(in); err == nil {
		t.Fatal("accepted identical ports")
	}
}
