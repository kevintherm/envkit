package ca

import (
	"context"
	"fmt"
	"runtime"

	"github.com/kevintherm/devkit/infra/sudo"
)

func (a Authority) Trust(ctx context.Context) error {
	if runtime.GOOS != "darwin" {
		return fmt.Errorf("automatic CA trust is supported on macOS")
	}
	cert, err := a.Init(ctx)
	if err != nil {
		return err
	}
	return sudo.Run(ctx, "Trusting the devkit root CA in the System keychain requires administrator access.", nil,
		"/usr/bin/security", "add-trusted-cert", "-d", "-r", "trustRoot", "-k", "/Library/Keychains/System.keychain", cert)
}
