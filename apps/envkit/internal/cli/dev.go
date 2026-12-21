package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func devCommand(sites usecase.Sites, services usecase.Services, admin Admin) *cobra.Command {
	root := &cobra.Command{
		Use: "dev <domain>", Short: "Run Vite and a live-rebuilding Go backend behind local HTTPS", Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, hostname := cmd.Context(), strings.ToLower(args[0])
			site, err := sites.Development(ctx, hostname)
			if err != nil {
				return err
			}
			return services.Files.WithLock(ctx, domain.InstanceID("dev-"+site.Domain), func() error {
				if _, err := services.Run(ctx, "start", []string{"nginx"}, 0); err != nil && !errors.Is(err, domain.ErrAlreadyRunning) {
					return err
				}
				warnUnresolvedHost(ctx, sites, site.Domain, cmd.ErrOrStderr())
				return admin.RunDev(ctx, site, cmd.OutOrStdout())
			})
		},
	}
	var project domain.DevProject
	init := &cobra.Command{
		Use: "init <domain>", Short: "Register a Vite and Go project as an nginx HTTPS site", Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			p := project
			var err error
			if p.Frontend, err = filepath.Abs(p.Frontend); err != nil {
				return err
			}
			if p.Backend, err = filepath.Abs(p.Backend); err != nil {
				return err
			}
			hostname := strings.ToLower(args[0])
			if err := sites.Add(cmd.Context(), domain.Site{Domain: hostname, TLS: true, Dev: &p}); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Registered %s. Run envkit hosts sync, then envkit restart nginx if nginx is already running.\n", hostname)
			return nil
		},
	}
	init.Flags().StringVar(&project.Frontend, "frontend", "frontend", "Vite project directory")
	init.Flags().StringVar(&project.Backend, "backend", "backend", "Go project directory to build and watch")
	init.Flags().StringVar(&project.Package, "go-package", ".", "Go main package relative to the backend directory")
	init.Flags().Uint16Var(&project.FrontendPort, "frontend-port", 5173, "Vite loopback port")
	init.Flags().Uint16Var(&project.BackendPort, "backend-port", 3001, "Go loopback port")
	root.AddCommand(init)
	return root
}

func devWorker(admin Admin) *cobra.Command {
	return &cobra.Command{
		Use: "dev-process-worker", Hidden: true, DisableFlagParsing: true, Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return admin.DevWorker(cmd.Context(), args[0], args[1], args[2:])
		},
	}
}
