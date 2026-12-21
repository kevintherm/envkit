package roadrunner

import (
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestPlanOwnsRoadRunnerListener(t *testing.T) {
	input := domain.ServiceInput{ID: "roadrunner", Root: "/project", Port: 18091,
		Paths:   domain.ServicePaths{Server: "/envkit/server/roadrunner"},
		Install: domain.Install{Bins: map[string]string{"rr": "/bin/rr"}},
		Project: []byte("version: '3'\nserver:\n  command: php worker.php\n  relay: pipes\nhttp:\n  address: 0.0.0.0:8080\n")}
	plan, err := plan(input)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Port.Host != "127.0.0.1" || plan.Port.Port != 18091 || strings.Contains(string(plan.Files[0].Data), "0.0.0.0") ||
		!strings.Contains(string(plan.Files[0].Data), "php worker.php") || plan.Process.Marker != plan.Files[0].Path {
		t.Fatalf("invalid plan: %+v", plan)
	}
	input.Project = append(input.Project, []byte("rpc:\n  listen: tcp://127.0.0.1:6001\n")...)
	if _, err := Service().Plan(input); err == nil {
		t.Fatal("unmanaged RPC listener accepted")
	}
}
