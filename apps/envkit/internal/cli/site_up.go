package cli

import (
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

type siteUpOptions struct {
	trust   bool
	noHosts bool
}

func siteUp(sites usecase.Sites, services usecase.Services, admin Admin) *cobra.Command {
	var options siteUpOptions
	cmd := &cobra.Command{
		Use: "up <site>", Short: "Start the site's dependencies and apply its web configuration",
		Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
			site, err := sites.Find(cmd.Context(), strings.ToLower(args[0]))
			if err != nil {
				return err
			}
			if err := validateSiteTrust(site, options.trust); err != nil {
				return usageError{err}
			}
			return options.run(cmd, sites, services, admin, site)
		},
	}
	options.flags(cmd)
	return cmd
}

func (o *siteUpOptions) flags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&o.trust, "trust", false, "Install the envkit CA in the local system trust store")
	cmd.Flags().BoolVar(&o.noHosts, "no-hosts", false, "Use existing hostname resolution and skip the system hosts update")
}

func validateSiteTrust(site domain.Site, trust bool) error {
	if trust && (!site.TLS || site.CA == domain.CAMkcert) {
		return fmt.Errorf("--trust applies to TLS sites that use the envkit CA; use mkcert -install for mkcert sites")
	}
	return nil
}

func (o siteUpOptions) retryFlags() string {
	var flags string
	if o.trust {
		flags += " --trust"
	}
	if o.noHosts {
		flags += " --no-hosts"
	}
	return flags
}

func (o siteUpOptions) run(cmd *cobra.Command, sites usecase.Sites, services usecase.Services, admin Admin, site domain.Site) error {
	ctx := cmd.Context()
	rows, err := sites.Up(ctx, services, site.Domain)
	if err := serviceResults(cmd, rows, err, false); err != nil {
		return err
	}
	if o.trust {
		if err := admin.Trust(ctx); err != nil {
			return fmt.Errorf("trust the local CA: %w", err)
		}
	}
	if !o.noHosts {
		entries, err := sites.HostEntries(ctx)
		if err != nil {
			return err
		}
		if err := admin.SyncHosts(ctx, entries); err != nil {
			return fmt.Errorf("sync local hostnames: %w", err)
		}
	}
	return nil
}
