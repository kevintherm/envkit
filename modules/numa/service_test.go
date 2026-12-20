package numa

import (
	"strings"
	"testing"

	"github.com/kevintherm/devkit/core/domain"
)

func TestPlanKeepsListenersOnLoopback(t *testing.T) {
	in := domain.ServiceInput{ID: "numa", Port: 15353, Ports: map[string]uint16{"api": 15380}, Hosts: []string{"site.test"},
		Paths:   domain.ServicePaths{Server: "/state/server/numa", Data: "/state/data/numa/0.25"},
		Install: domain.Install{Bins: map[string]string{"numa": "/bin/numa"}}}
	plan, err := Service().Plan(in)
	if err != nil {
		t.Fatal(err)
	}
	conf := string(plan.Files[0].Data)
	for _, want := range []string{`bind_addr = "127.0.0.1:15353"`, "api_port = 15380", `api_bind_addr = "127.0.0.1"`,
		"[proxy]\nenabled = false", "[dot]\nenabled = false", `domain = "site.test"`} {
		if !strings.Contains(conf, want) {
			t.Errorf("config missing %q:\n%s", want, conf)
		}
	}
	if plan.Port.Port != 15380 || plan.Process.Env["HOME"] != "/state/server/numa" || plan.Process.Args[1] != plan.Process.Marker {
		t.Fatalf("plan = %+v", plan)
	}
	in.Ports["api"] = 15353
	if _, err := Service().Plan(in); err == nil {
		t.Fatal("accepted identical DNS and API ports")
	}
}
