package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// Podman drives the user's podman CLI: machines, containers and images. It
// manages podman's own state and writes nothing to podman's config.
type Podman struct {
	Inventory Inventory
	Commands  boundary.Commands
}

func (p Podman) binary(ctx context.Context) (string, error) {
	installs, err := p.Inventory.Installed(ctx, "podman")
	if err != nil {
		return "", err
	}
	for _, install := range installs {
		if bin := install.Bins["podman"]; bin != "" {
			return bin, nil
		}
	}
	return "", fmt.Errorf("podman not found; install it with `brew install podman` or from podman.io")
}

func (p Podman) output(ctx context.Context, args ...string) ([]byte, error) {
	bin, err := p.binary(ctx)
	if err != nil {
		return nil, err
	}
	return p.Commands.Output(ctx, bin, args...)
}

func (p Podman) stream(ctx context.Context, out io.Writer, args ...string) error {
	bin, err := p.binary(ctx)
	if err != nil {
		return err
	}
	return p.Commands.Stream(ctx, out, bin, args...)
}

func (p Podman) Machines(ctx context.Context) ([]domain.PodmanMachine, error) {
	data, err := p.output(ctx, "machine", "list", "--format", "json")
	if err != nil {
		return nil, err
	}
	return decodeMachines(data)
}

func (p Podman) InitMachine(ctx context.Context, init domain.PodmanMachineInit, out io.Writer) error {
	args, err := init.Args()
	if err != nil {
		return err
	}
	return p.stream(ctx, out, args...)
}

// Machine starts, stops or removes a machine. Removing deletes its disk.
func (p Podman) Machine(ctx context.Context, action, name string, out io.Writer) error {
	if err := domain.ValidatePodmanName("machine", name); err != nil {
		return err
	}
	switch action {
	case "start", "stop":
		return p.stream(ctx, out, "machine", action, "--", name)
	case "rm":
		return p.stream(ctx, out, "machine", "rm", "--force", "--", name)
	}
	return fmt.Errorf("unknown machine action %q", action)
}

// scope returns the --connection arguments for a machine. An empty machine
// means podman's default connection.
func (p Podman) scope(ctx context.Context, machine string) ([]string, error) {
	if machine == "" {
		return nil, nil
	}
	if err := domain.ValidatePodmanName("machine", machine); err != nil {
		return nil, err
	}
	data, err := p.output(ctx, "machine", "inspect", "--", machine)
	if err != nil {
		return nil, err
	}
	var info []struct{ Rootful bool }
	if err := json.Unmarshal(data, &info); err != nil || len(info) != 1 {
		return nil, fmt.Errorf("unexpected `podman machine inspect` output for %s", machine)
	}
	data, err = p.output(ctx, "system", "connection", "ls", "--format", "json")
	if err != nil {
		return nil, err
	}
	var destinations []domain.PodmanDestination
	if err := json.Unmarshal(data, &destinations); err != nil {
		return nil, fmt.Errorf("decode podman connections: %w", err)
	}
	return []string{"--connection", domain.PodmanConnectionName(machine, destinations, info[0].Rootful)}, nil
}

func (p Podman) Containers(ctx context.Context, machine string) ([]domain.PodmanContainer, error) {
	scope, err := p.scope(ctx, machine)
	if err != nil {
		return nil, err
	}
	data, err := p.output(ctx, append(scope, "ps", "--all", "--format", "json")...)
	if err != nil {
		return nil, err
	}
	return decodeContainers(data, machine)
}

// Container starts, stops or force-removes a container.
func (p Podman) Container(ctx context.Context, machine, action, name string, out io.Writer) error {
	if err := domain.ValidatePodmanName("container", name); err != nil {
		return err
	}
	verb := map[string][]string{"start": {"start"}, "stop": {"stop"}, "rm": {"rm", "--force"}}[action]
	if verb == nil {
		return fmt.Errorf("unknown container action %q", action)
	}
	scope, err := p.scope(ctx, machine)
	if err != nil {
		return err
	}
	return p.stream(ctx, out, append(append(scope, verb...), "--", name)...)
}

func (p Podman) Images(ctx context.Context, machine string) ([]domain.PodmanImage, error) {
	scope, err := p.scope(ctx, machine)
	if err != nil {
		return nil, err
	}
	data, err := p.output(ctx, append(scope, "images", "--format", "json")...)
	if err != nil {
		return nil, err
	}
	return decodeImages(data)
}

// Image pulls or removes an image. Removal fails while a container uses it.
func (p Podman) Image(ctx context.Context, machine, action, ref string, out io.Writer) error {
	if err := domain.ValidatePodmanImage(ref); err != nil {
		return err
	}
	verb := map[string]string{"pull": "pull", "rm": "rmi"}[action]
	if verb == "" {
		return fmt.Errorf("unknown image action %q", action)
	}
	scope, err := p.scope(ctx, machine)
	if err != nil {
		return err
	}
	return p.stream(ctx, out, append(scope, verb, "--", ref)...)
}
