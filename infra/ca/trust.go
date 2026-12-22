package ca

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kevintherm/envkit/infra/sudo"
)

func (a Authority) Trust(ctx context.Context) error {
	cert, err := a.Init(ctx)
	if err != nil {
		return err
	}
	switch runtime.GOOS {
	case "darwin":
		return sudo.Run(ctx, "Trusting the envkit root CA in the System keychain requires administrator access.", nil,
			"/usr/bin/security", "add-trusted-cert", "-d", "-r", "trustRoot", "-k", "/Library/Keychains/System.keychain", cert)
	case "linux":
		return trustLinux(ctx, cert)
	default:
		return fmt.Errorf("system CA trust is unavailable on %s", runtime.GOOS)
	}
}

func trustLinux(ctx context.Context, cert string) error {
	for _, store := range []struct{ dir, command, arg string }{
		{"/etc/pki/ca-trust/source/anchors", "/usr/bin/update-ca-trust", "extract"},
		{"/usr/local/share/ca-certificates", "/usr/sbin/update-ca-certificates", ""},
	} {
		if info, err := os.Stat(store.dir); err != nil || !info.IsDir() {
			continue
		}
		if _, err := os.Stat(store.command); err != nil {
			continue
		}
		data, err := os.ReadFile(cert)
		if err != nil {
			return err
		}
		digest := sha256.Sum256(data)
		name := filepath.Join(store.dir, fmt.Sprintf("envkit-%x.crt", digest[:12]))
		if err := sudo.Run(ctx, "Installing the public envkit CA in the system trust store requires administrator access.", nil,
			"/usr/bin/install", "-m", "0644", "--", cert, name); err != nil {
			return err
		}
		args := []string{store.command}
		if store.arg != "" {
			args = append(args, store.arg)
		}
		return sudo.Run(ctx, "Refreshing system certificate trust requires administrator access.", nil, args...)
	}
	return fmt.Errorf("no supported Linux CA store found; install the certificate printed by envkit ca init using your distribution's trust tools")
}
