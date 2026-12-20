package domain

import (
	"slices"
	"testing"
)

func TestPodmanConnectionName(t *testing.T) {
	both := []PodmanDestination{{Name: "m"}, {Name: "m-root"}, {Name: "other", Default: true}}
	for _, tc := range []struct {
		name    string
		dests   []PodmanDestination
		rootful bool
		want    string
	}{
		{"rootless by default", both, false, "m"},
		{"rootful flag", both, true, "m-root"},
		{"default wins", []PodmanDestination{{Name: "m"}, {Name: "m-root", Default: true}}, false, "m-root"},
		{"default rootless wins over flag", []PodmanDestination{{Name: "m", Default: true}, {Name: "m-root"}}, true, "m"},
		{"only root exists", []PodmanDestination{{Name: "m-root"}}, false, "m-root"},
		{"nothing registered", nil, true, "m"},
	} {
		if got := PodmanConnectionName("m", tc.dests, tc.rootful); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPodmanMachineInitArgs(t *testing.T) {
	args, err := PodmanMachineInit{Name: "dev", CPUs: 2, MemoryMiB: 4096, Rootful: true, Now: true}.Args()
	want := []string{"machine", "init", "--cpus", "2", "--memory", "4096", "--rootful=true", "--now", "--", "dev"}
	if err != nil || !slices.Equal(args, want) {
		t.Fatalf("args = %q, %v", args, err)
	}
	if _, err := (PodmanMachineInit{Name: "--rm"}).Args(); err == nil {
		t.Fatal("accepted a flag as a machine name")
	}
}

func TestPodmanValidation(t *testing.T) {
	for _, ok := range []string{"docker.io/library/redis:7", "quay.io/podman/hello@sha256:abc", "a1b2c3"} {
		if err := ValidatePodmanImage(ok); err != nil {
			t.Errorf("rejected %q: %v", ok, err)
		}
	}
	for _, bad := range []string{"-f", "", "redis 7", "a;b"} {
		if ValidatePodmanImage(bad) == nil || ValidatePodmanName("container", bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
