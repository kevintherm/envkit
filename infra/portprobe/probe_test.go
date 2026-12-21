//go:build integration

package portprobe

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"strings"
	"testing"

	"github.com/kevintherm/envkit/core/domain"
)

func TestOccupiedPort(t *testing.T) {
	if _, err := exec.LookPath("lsof"); err != nil {
		t.Skipf("lsof required to verify the port owner's name: %v", err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := uint16(listener.Addr().(*net.TCPAddr).Port)
	spec := domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: port}
	err = (Probe{}).Check(context.Background(), spec)
	if !errors.Is(err, domain.ErrPortInUse) || !strings.Contains(err.Error(), "portprobe") {
		t.Fatalf("occupied port = %v", err)
	}
	listener.Close()
	if err := (Probe{}).Check(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
}
