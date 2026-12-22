package cli

import (
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func siteSetup(sites usecase.Sites, services usecase.Services, admin Admin) *cobra.Command {
	var trust, restart bool
	cmd := &cobra.Command{Use: "setup <site>", Short: "Sync local hostnames and optionally prepare HTTPS and restart the web server", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		site, err := sites.Find(ctx, strings.ToLower(args[0]))
		if err != nil {
			return err
		}
		if trust && (!site.TLS || site.CA == domain.CAMkcert) {
			return fmt.Errorf("--trust applies to TLS sites that use the envkit CA; use mkcert -install for mkcert sites")
		}
		entries, err := sites.HostEntries(ctx)
		if err != nil {
			return err
		}
		if trust {
			if err := admin.Trust(ctx); err != nil {
				return err
			}
		}
		if err := admin.SyncHosts(ctx, entries); err != nil {
			return err
		}
		if restart {
			rows, err := services.Run(ctx, "restart", []string{site.WebServer()}, 0)
			return serviceResults(cmd, rows, err, false)
		}
		return nil
	}}
	cmd.Flags().BoolVar(&trust, "trust", false, "Install the envkit CA in the local system trust store")
	cmd.Flags().BoolVar(&restart, "restart", false, "Restart the selected web server to apply the site configuration")
	return cmd
}
