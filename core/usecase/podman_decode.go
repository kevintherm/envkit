package usecase

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kevintherm/devkit/core/domain"
)

// looseString accepts a JSON string or number; podman versions differ.
type looseString string

func (s *looseString) UnmarshalJSON(data []byte) error {
	var text string
	if json.Unmarshal(data, &text) == nil {
		*s = looseString(text)
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	*s = looseString(number.String())
	return nil
}

func decodeMachines(data []byte) ([]domain.PodmanMachine, error) {
	var rows []struct {
		Name                       string
		Default, Running, Starting bool
		CPUs                       uint64
		Memory, DiskSize, LastUp   looseString
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("decode podman machines: %w", err)
	}
	out := make([]domain.PodmanMachine, len(rows))
	for i, r := range rows {
		out[i] = domain.PodmanMachine{Name: r.Name, Default: r.Default, Running: r.Running, Starting: r.Starting,
			CPUs: r.CPUs, Memory: string(r.Memory), DiskSize: string(r.DiskSize), LastUp: string(r.LastUp)}
	}
	return out, nil
}

func decodeContainers(data []byte, machine string) ([]domain.PodmanContainer, error) {
	var rows []struct {
		ID           string `json:"Id"`
		Names        []string
		Image, State string
		// "Ports" is null for containers that publish nothing.
		Ports []struct {
			HostPort      uint16 `json:"host_port"`
			ContainerPort uint16 `json:"container_port"`
			Protocol      string `json:"protocol"`
		}
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("decode podman containers: %w", err)
	}
	out := make([]domain.PodmanContainer, len(rows))
	for i, r := range rows {
		ports := make([]domain.PodmanPort, len(r.Ports))
		for j, p := range r.Ports {
			ports[j] = domain.PodmanPort{Host: p.HostPort, Container: p.ContainerPort, Protocol: p.Protocol}
		}
		out[i] = domain.PodmanContainer{ID: r.ID, Names: r.Names, Image: r.Image, State: strings.ToLower(r.State),
			Ports: ports, Machine: machine}
	}
	return out, nil
}

func decodeImages(data []byte) ([]domain.PodmanImage, error) {
	var rows []struct {
		ID        string `json:"Id"`
		Names     []string
		Size      int64
		CreatedAt string
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("decode podman images: %w", err)
	}
	out := make([]domain.PodmanImage, len(rows))
	for i, r := range rows {
		out[i] = domain.PodmanImage{ID: r.ID, Names: r.Names, Size: r.Size, Created: r.CreatedAt}
	}
	return out, nil
}
