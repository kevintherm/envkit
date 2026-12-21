package usecase

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type podmanDiscovery struct{}

func (podmanDiscovery) Installed(context.Context, boundary.Module) ([]domain.Install, error) {
	return []domain.Install{{Module: "podman", Bins: map[string]string{"podman": "/opt/podman/bin/podman"}}}, nil
}

// fakePodman answers by the joined argument list and records every call.
type fakePodman struct {
	replies map[string]string
	calls   []string
}

func (f *fakePodman) Output(_ context.Context, bin string, args ...string) ([]byte, error) {
	key := strings.Join(args, " ")
	f.calls = append(f.calls, key)
	if reply, ok := f.replies[key]; ok && bin == "/opt/podman/bin/podman" {
		return []byte(reply), nil
	}
	return nil, fmt.Errorf("unexpected podman %s", key)
}

func (f *fakePodman) Stream(_ context.Context, _ io.Writer, _ string, args ...string) error {
	f.calls = append(f.calls, strings.Join(args, " "))
	return nil
}

func newPodman(replies map[string]string) (Podman, *fakePodman) {
	fake := &fakePodman{replies: replies}
	inv := Inventory{Registry: boundary.NewRegistry([]boundary.Module{{Name: "podman"}}), Discovery: podmanDiscovery{}}
	return Podman{Inventory: inv, Commands: fake}, fake
}

func TestPodmanScopesCommandsToTheMachineConnection(t *testing.T) {
	ctx := context.Background()
	p, fake := newPodman(map[string]string{
		"machine list --format json": `[{"Name":"dev","Default":true,"Running":true,"CPUs":4,"Memory":"2147483648","DiskSize":100}]`,
		"machine inspect -- dev":     `[{"Rootful":true}]`,
		"system connection ls --format json": `[{"Name":"dev","URI":"ssh://core@127.0.0.1:1/run/user/501/podman/podman.sock"},
			{"Name":"dev-root","URI":"ssh://root@127.0.0.1:1/run/podman/podman.sock"}]`,
		"--connection dev-root ps --all --format json": `[{"Id":"abc","Names":["web"],"Image":"nginx","State":"Running","Ports":null},
			{"Id":"def","Names":["db"],"Image":"redis","State":"exited","Ports":[{"host_port":6380,"container_port":6379,"protocol":"tcp"}]}]`,
		"--connection dev-root images --format json": `[{"Id":"img1","Names":["docker.io/library/nginx:latest"],"Size":1024,"CreatedAt":"2026-12-01"}]`,
	})
	machines, err := p.Machines(ctx)
	if err != nil || len(machines) != 1 || machines[0].DiskSize != "100" || !machines[0].Running {
		t.Fatalf("machines = %+v, %v", machines, err)
	}
	containers, err := p.Containers(ctx, "dev")
	if err != nil || len(containers) != 2 || containers[0].State != "running" || len(containers[0].Ports) != 0 ||
		containers[1].Ports[0].Host != 6380 || containers[1].Machine != "dev" {
		t.Fatalf("containers = %+v, %v", containers, err)
	}
	images, err := p.Images(ctx, "dev")
	if err != nil || len(images) != 1 || images[0].Size != 1024 {
		t.Fatalf("images = %+v, %v", images, err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(p.Container(ctx, "dev", "rm", "web", io.Discard))
	must(p.Image(ctx, "", "pull", "docker.io/library/redis:7", io.Discard))
	must(p.Machine(ctx, "stop", "dev", io.Discard))
	for _, want := range []string{"--connection dev-root rm --force -- web", "pull -- docker.io/library/redis:7", "machine stop -- dev"} {
		if !slices.Contains(fake.calls, want) {
			t.Errorf("missing call %q in %q", want, fake.calls)
		}
	}
}

func TestPodmanRejectsFlagsAsNames(t *testing.T) {
	ctx := context.Background()
	p, fake := newPodman(nil)
	for _, err := range []error{
		p.Machine(ctx, "rm", "--all", io.Discard),
		p.Container(ctx, "", "rm", "-a", io.Discard),
		p.Image(ctx, "", "rm", "--all", io.Discard),
		p.Machine(ctx, "reset", "dev", io.Discard),
	} {
		if err == nil {
			t.Error("accepted an unsafe podman call")
		}
	}
	if len(fake.calls) != 0 {
		t.Fatalf("podman ran: %q", fake.calls)
	}
}
