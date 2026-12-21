package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/kevintherm/envkit/apps/envkit/internal/cli"
	"github.com/kevintherm/envkit/apps/envkit/internal/wire"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	inventory, services, sites, admin := wire.Build()
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, inventory, services, sites, admin)
	cancel()
	os.Exit(code)
}
