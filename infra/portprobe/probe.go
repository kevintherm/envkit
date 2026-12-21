package portprobe

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/kevintherm/envkit/core/domain"
)

type Probe struct{}

func (Probe) Check(ctx context.Context, spec domain.PortSpec) error {
	if spec.Port == 0 {
		return fmt.Errorf("invalid service port 0")
	}
	addr := net.JoinHostPort(spec.Host, strconv.Itoa(int(spec.Port)))
	config := net.ListenConfig{}
	protocol := "TCP"
	var err error
	switch spec.Network {
	case "tcp", "tcp4", "tcp6":
		var listener net.Listener
		listener, err = config.Listen(ctx, spec.Network, addr)
		if err == nil {
			return listener.Close()
		}
	case "udp", "udp4", "udp6":
		protocol = "UDP"
		var listener net.PacketConn
		listener, err = config.ListenPacket(ctx, spec.Network, addr)
		if err == nil {
			return listener.Close()
		}
	default:
		return fmt.Errorf("unsupported network %q", spec.Network)
	}
	if !errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("probe %s %s: %w", spec.Network, addr, err)
	}
	owners, ownerErr := portOwners(ctx, protocol, spec)
	if ownerErr != nil {
		return fmt.Errorf("%w: %s %s: could not identify owner: %v", domain.ErrPortInUse, spec.Network, addr, ownerErr)
	}
	return fmt.Errorf("%w: %s %s held by %s", domain.ErrPortInUse, spec.Network, addr, strings.Join(owners, ", "))
}

func portOwners(ctx context.Context, protocol string, spec domain.PortSpec) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	family := ""
	if strings.HasSuffix(spec.Network, "4") || (net.ParseIP(spec.Host) != nil && net.ParseIP(spec.Host).To4() != nil) {
		family = "4"
	} else if strings.HasSuffix(spec.Network, "6") || strings.Contains(spec.Host, ":") {
		family = "6"
	}
	args := []string{"-nP", "-a", "-i" + family + protocol + ":" + strconv.Itoa(int(spec.Port)), "-Fpcn"}
	if protocol == "TCP" {
		args = append(args, "-sTCP:LISTEN")
	}
	output, err := exec.CommandContext(ctx, "lsof", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("lsof: %w", err)
	}
	var owners []string
	var pid, name string
	for _, line := range strings.Split(string(output), "\n") {
		if len(line) < 2 {
			continue
		}
		switch line[0] {
		case 'p':
			pid, name = line[1:], ""
		case 'c':
			name = line[1:]
		case 'n':
			endpoint := strings.SplitN(line[1:], "->", 2)[0]
			host, _, err := net.SplitHostPort(endpoint)
			if err == nil && name != "" && (host == "*" || spec.Host == "" || spec.Host == "0.0.0.0" || spec.Host == "::" || host == spec.Host) {
				owners = append(owners, fmt.Sprintf("%s (PID %s)", name, pid))
			}
		}
	}
	if len(owners) == 0 {
		return nil, fmt.Errorf("no matching process visible to lsof")
	}
	slices.Sort(owners)
	return slices.Compact(owners), nil
}
