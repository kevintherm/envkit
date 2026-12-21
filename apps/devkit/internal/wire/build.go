package wire

import (
	"context"
	"os"

	"github.com/kevintherm/devkit/apps/devkit/internal/cli"
	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/usecase"
	"github.com/kevintherm/devkit/infra/brew"
	"github.com/kevintherm/devkit/infra/ca"
	"github.com/kevintherm/devkit/infra/cloudflare"
	"github.com/kevintherm/devkit/infra/command"
	"github.com/kevintherm/devkit/infra/config"
	"github.com/kevintherm/devkit/infra/discover"
	"github.com/kevintherm/devkit/infra/dnsserve"
	"github.com/kevintherm/devkit/infra/flyenvdata"
	"github.com/kevintherm/devkit/infra/ftpauth"
	"github.com/kevintherm/devkit/infra/ftpserve"
	"github.com/kevintherm/devkit/infra/hosts"
	"github.com/kevintherm/devkit/infra/httpserve"
	"github.com/kevintherm/devkit/infra/mkcert"
	"github.com/kevintherm/devkit/infra/online"
	"github.com/kevintherm/devkit/infra/paths"
	"github.com/kevintherm/devkit/infra/portprobe"
	"github.com/kevintherm/devkit/infra/proc"
	"github.com/kevintherm/devkit/infra/secret"
	"github.com/kevintherm/devkit/infra/serviceio"
	"github.com/kevintherm/devkit/infra/sudo"
	"github.com/kevintherm/devkit/modules/inventory"
)

func Build() (usecase.Inventory, usecase.Services, usecase.Sites, cli.Admin) {
	layout := paths.Resolve()
	repo := config.Repo{Paths: layout}
	scanner := discover.Scanner{Paths: layout, FlyEnv: paths.FlyEnvRoot(), Cellars: paths.HomebrewCellars()}
	executable, _ := os.Executable()
	catalog := usecase.Inventory{
		Registry:  inventory.Registry(executable),
		Discovery: scanner,
		Catalog:   online.Catalog{},
		Archives:  online.Installer{Paths: layout},
		Brew:      brew.Installer{},
		Processes: proc.Runner{Paths: layout, Elevate: func(ctx context.Context, reason string, args ...string) error {
			return sudo.Run(ctx, reason, nil, args...)
		}},
	}
	authority := ca.Authority{Paths: layout}
	secrets := secret.Store{Paths: layout}
	tunnel := usecase.Tunnel{Config: repo, API: cloudflare.Client{}, Secrets: secrets}
	services := usecase.Services{
		Registry: catalog.Registry, Discovery: catalog.Discovery, Processes: catalog.Processes,
		Ports: portprobe.Probe{}, Config: repo, CA: authority, Files: serviceio.Files{Layout: layout},
		Ready: serviceio.Readiness{}, Mkcert: mkcert.Issuer{Paths: layout},
		Provisioners: map[string]boundary.Provisioner{"cloudflare-tunnel": tunnel},
		FlyEnv:       flyenvdata.Source{Root: paths.FlyEnvRoot()}, Importer: serviceio.Files{Layout: layout},
	}
	sites := usecase.Sites{Config: repo, Importer: scanner, Registry: catalog.Registry}
	admin := cli.Admin{
		CA: authority, Trust: authority.Trust, SyncHosts: hosts.Sync, ApplyHosts: hosts.Apply, Tunnel: tunnel,
		FTP:     usecase.FTP{Config: repo, Host: ftpauth.Host{}},
		Podman:  usecase.Podman{Inventory: catalog, Commands: command.Runner{}},
		Secrets: secrets, NonInteractive: sudo.NonInteractive,
		ServeStatic: func(ctx context.Context, cfg string) error { return httpserve.Run(ctx, layout, cfg) },
		ServeDNS:    func(ctx context.Context, cfg string) error { return dnsserve.Run(ctx, layout, cfg) },
		ServeFTP:    func(ctx context.Context, cfg string) error { return ftpserve.Run(ctx, layout, cfg) },
	}
	return catalog, services, sites, admin
}
