package wire

import (
	"context"
	"os"

	"github.com/kevintherm/envkit/apps/envkit/internal/cli"
	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/kevintherm/envkit/infra/brew"
	"github.com/kevintherm/envkit/infra/ca"
	"github.com/kevintherm/envkit/infra/cloudflare"
	"github.com/kevintherm/envkit/infra/command"
	"github.com/kevintherm/envkit/infra/config"
	"github.com/kevintherm/envkit/infra/dev"
	"github.com/kevintherm/envkit/infra/discover"
	"github.com/kevintherm/envkit/infra/dnsserve"
	"github.com/kevintherm/envkit/infra/flyenvdata"
	"github.com/kevintherm/envkit/infra/ftpauth"
	"github.com/kevintherm/envkit/infra/ftpserve"
	"github.com/kevintherm/envkit/infra/hosts"
	"github.com/kevintherm/envkit/infra/httpserve"
	"github.com/kevintherm/envkit/infra/mkcert"
	"github.com/kevintherm/envkit/infra/online"
	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/portprobe"
	"github.com/kevintherm/envkit/infra/proc"
	"github.com/kevintherm/envkit/infra/projectrun"
	"github.com/kevintherm/envkit/infra/secret"
	"github.com/kevintherm/envkit/infra/serviceio"
	"github.com/kevintherm/envkit/infra/sitecheck"
	"github.com/kevintherm/envkit/infra/startup"
	"github.com/kevintherm/envkit/infra/sudo"
	"github.com/kevintherm/envkit/modules/inventory"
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
		Executable: executable,
		Registry:   catalog.Registry, Discovery: catalog.Discovery, Processes: catalog.Processes,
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
		ServeStatic:         func(ctx context.Context, cfg string) error { return httpserve.Run(ctx, layout, cfg) },
		ServeDNS:            func(ctx context.Context, cfg string) error { return dnsserve.Run(ctx, layout, cfg) },
		ServeFTP:            func(ctx context.Context, cfg string) error { return ftpserve.Run(ctx, layout, cfg) },
		RunDev:              dev.Runner{Paths: layout}.Run,
		RunProject:          projectrun.Runner{Paths: layout}.Run,
		ReadFlyEnvWorkspace: flyenvdata.ReadWorkspace,
		FollowLog:           (serviceio.Files{Layout: layout}).FollowLog,
		CheckSite:           sitecheck.Run,
		ConfigureBoot:       (startup.Systemd{Paths: layout, Executable: executable}).Configure,
		WaitBootPort:        startup.WaitPort,
		DevWorker:           proc.Runner{Paths: layout}.ForegroundWorker,
	}
	return catalog, services, sites, admin
}
