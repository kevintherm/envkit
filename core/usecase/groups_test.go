package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type groupProcesses struct {
	running map[domain.InstanceID]bool
	starts  []domain.InstanceID
	stops   []domain.InstanceID
	failure error
}

func (p *groupProcesses) Status(_ context.Context, id domain.InstanceID) (domain.Status, error) {
	if p.running[id] {
		return domain.Status{Instance: id, State: "running", PID: 42}, nil
	}
	return domain.Status{Instance: id, State: "stopped"}, nil
}

func (p *groupProcesses) Start(ctx context.Context, spec domain.ProcessSpec) (domain.Status, error) {
	p.starts = append(p.starts, spec.ID)
	if spec.ID == "second" && p.failure != nil {
		return domain.Status{}, p.failure
	}
	p.running[spec.ID] = true
	return p.Status(ctx, spec.ID)
}

func (p *groupProcesses) Stop(_ context.Context, id domain.InstanceID, _ domain.Signal) error {
	p.stops = append(p.stops, id)
	if id == "second" && p.failure != nil {
		return p.failure
	}
	delete(p.running, id)
	return nil
}

type groupFiles struct{ stateFiles }

func (groupFiles) Prepare(context.Context, domain.ServicePlan) error { return nil }
func (groupFiles) LogTail(context.Context, domain.InstanceID, int) (string, error) {
	return "", nil
}

type groupReady struct{}

func (groupReady) Wait(ctx context.Context, _ domain.ServicePlan, alive func(context.Context) error) error {
	return alive(ctx)
}

func groupServices() (Services, *groupProcesses) {
	processes := &groupProcesses{running: map[domain.InstanceID]bool{}, failure: errors.New("service failed")}
	service := &boundary.Service{Binary: "mysqld", Plan: func(in domain.ServiceInput) (domain.ServicePlan, error) {
		return domain.ServicePlan{Process: domain.ProcessSpec{ID: in.ID}}, nil
	}}
	return Services{
		Registry: boundary.NewRegistry([]boundary.Module{
			{Name: "first", Service: service}, {Name: "second", Service: service}, {Name: "third", Service: service},
		}),
		Config: &memConfig{doc: map[string]json.RawMessage{
			"groups": json.RawMessage(`{"stack":{"name":"stack","instances":["first","second","third"]}}`),
		}},
		Discovery: versionDiscovery{version: "1.0"}, Processes: processes, Files: groupFiles{}, Ready: groupReady{},
	}, processes
}

func TestGroupUpStopsAfterFailure(t *testing.T) {
	s, processes := groupServices()
	results, err := s.RunGroup(context.Background(), "start", "stack")
	if !errors.Is(err, processes.failure) || len(results) != 3 {
		t.Fatalf("group up = %+v, %v", results, err)
	}
	if results[0].State != domain.OK || results[1].State != domain.Failed ||
		results[2].Target != "third" || results[2].State != domain.Skipped || !strings.Contains(results[2].Reason, "second") {
		t.Fatalf("unexpected group outcomes: %+v", results)
	}
	if !slices.Equal(processes.starts, []domain.InstanceID{"first", "second"}) || len(processes.stops) != 0 || !processes.running["first"] {
		t.Fatalf("started %v, stopped %v, running %v", processes.starts, processes.stops, processes.running)
	}
}

func TestGroupUpContinuesPastRunningMember(t *testing.T) {
	s, processes := groupServices()
	processes.running["first"] = true
	processes.failure = nil
	results, err := s.RunGroup(context.Background(), "start", "stack")
	if err != nil || len(results) != 3 || results[0].State != domain.Skipped ||
		results[0].ID != "first" || !strings.Contains(results[0].Reason, "already running") {
		t.Fatalf("group up = %+v, %v", results, err)
	}
	if !slices.Equal(processes.starts, []domain.InstanceID{"second", "third"}) {
		t.Fatalf("started %v", processes.starts)
	}
}

func TestGroupDownAttemptsEveryMemberInReverse(t *testing.T) {
	s, processes := groupServices()
	results, err := s.RunGroup(context.Background(), "stop", "stack")
	if !errors.Is(err, processes.failure) || len(results) != 3 ||
		!slices.Equal(processes.stops, []domain.InstanceID{"third", "second", "first"}) {
		t.Fatalf("group down = %+v, %v; stopped %v", results, err, processes.stops)
	}
}

func TestDirectStartStillAttemptsEveryTarget(t *testing.T) {
	s, processes := groupServices()
	results, err := s.Run(context.Background(), "start", []string{"first", "second", "third"}, 0)
	if !errors.Is(err, processes.failure) || len(results) != 3 ||
		!slices.Equal(processes.starts, []domain.InstanceID{"first", "second", "third"}) {
		t.Fatalf("start = %+v, %v; started %v", results, err, processes.starts)
	}
}
