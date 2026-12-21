package mailpit

import (
	"slices"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestPlanBindsLoopbackPorts(t *testing.T) {
	in := domain.ServiceInput{ID: "mailpit", Port: 18025, Ports: map[string]uint16{"smtp": 11025},
		Paths:   domain.ServicePaths{Server: "/state/server/mailpit", Data: "/state/data/mailpit/1.35"},
		Install: domain.Install{Bins: map[string]string{"mailpit": "/bin/mailpit"}}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--database=/state/data/mailpit/1.35/mailpit.db", "--smtp-auth-accept-any", "--smtp", "127.0.0.1:11025"} {
		if !slices.Contains(plan.Process.Args, want) {
			t.Errorf("args %q missing %q", plan.Process.Args, want)
		}
	}
	if plan.Port.Port != 18025 || plan.Port.Host != "127.0.0.1" || plan.ReadyPath == "" ||
		len(plan.ExtraPorts) != 1 || plan.ExtraPorts[0].Port != 11025 {
		t.Fatalf("plan = %+v", plan)
	}
	in.Ports["smtp"] = 18025
	if _, err := Service().Plan(in); err == nil {
		t.Fatal("accepted identical ports")
	}
}
