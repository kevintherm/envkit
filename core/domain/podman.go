package domain

import (
	"fmt"
	"regexp"
	"strconv"
)

// PodmanMachine is one row of `podman machine list`.
type PodmanMachine struct {
	Name     string `json:"name"`
	Default  bool   `json:"default"`
	Running  bool   `json:"running"`
	Starting bool   `json:"starting"`
	CPUs     uint64 `json:"cpus"`
	Memory   string `json:"memory"`
	DiskSize string `json:"disk_size"`
	LastUp   string `json:"last_up,omitempty"`
}

// PodmanDestination is one row of `podman system connection ls`.
type PodmanDestination struct {
	Name      string `json:"Name"`
	URI       string `json:"URI"`
	Default   bool   `json:"Default"`
	IsMachine bool   `json:"IsMachine"`
}

type PodmanPort struct {
	Host      uint16 `json:"host"`
	Container uint16 `json:"container"`
	Protocol  string `json:"protocol,omitempty"`
}

type PodmanContainer struct {
	ID      string       `json:"id"`
	Names   []string     `json:"names"`
	Image   string       `json:"image"`
	State   string       `json:"state"`
	Ports   []PodmanPort `json:"ports"`
	Machine string       `json:"machine,omitempty"`
}

type PodmanImage struct {
	ID      string   `json:"id"`
	Names   []string `json:"names"`
	Size    int64    `json:"size"`
	Created string   `json:"created"`
}

// PodmanMachineInit holds the `podman machine init` options envkit offers.
type PodmanMachineInit struct {
	Name      string
	CPUs      uint
	MemoryMiB uint
	DiskGiB   uint
	Rootful   bool
	Now       bool
}

var (
	podmanName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)
	podmanImage = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/:@+-]{0,254}$`)
)

// ValidatePodmanName accepts machine and container names or IDs. Rejecting a
// leading '-' keeps a name from being read as a podman flag.
func ValidatePodmanName(kind, name string) error {
	if !podmanName.MatchString(name) {
		return fmt.Errorf("invalid podman %s name %q", kind, name)
	}
	return nil
}

// ValidatePodmanImage accepts image references and IDs.
func ValidatePodmanImage(ref string) error {
	if !podmanImage.MatchString(ref) {
		return fmt.Errorf("invalid image reference %q", ref)
	}
	return nil
}

// Args returns `podman machine init` arguments. Zero sizes keep podman's defaults.
func (m PodmanMachineInit) Args() ([]string, error) {
	if err := ValidatePodmanName("machine", m.Name); err != nil {
		return nil, err
	}
	args := []string{"machine", "init"}
	for _, opt := range []struct {
		flag  string
		value uint
	}{{"--cpus", m.CPUs}, {"--memory", m.MemoryMiB}, {"--disk-size", m.DiskGiB}} {
		if opt.value != 0 {
			args = append(args, opt.flag, strconv.FormatUint(uint64(opt.value), 10))
		}
	}
	args = append(args, "--rootful="+strconv.FormatBool(m.Rootful))
	if m.Now {
		args = append(args, "--now")
	}
	return append(args, "--", m.Name), nil
}

// PodmanConnectionName picks the connection for a machine the way the podman
// CLI does. A rootful machine registers "<name>-root" next to "<name>", and
// `machine set --rootful` moves the default between them. Follow the
// machine's default destination, then its rootful flag, then whichever one
// exists. Ported from FlyEnv's Podman/connection.ts.
func PodmanConnectionName(machine string, destinations []PodmanDestination, rootful bool) string {
	root := machine + "-root"
	var hasRoot, hasRootless bool
	for _, d := range destinations {
		if d.Name != machine && d.Name != root {
			continue
		}
		if d.Default {
			return d.Name
		}
		hasRoot = hasRoot || d.Name == root
		hasRootless = hasRootless || d.Name == machine
	}
	if hasRoot && (rootful || !hasRootless) {
		return root
	}
	return machine
}
