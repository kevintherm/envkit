package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

type usageError struct{ error }

func Run(ctx context.Context, args []string, out, stderr io.Writer, inventory usecase.Inventory, services usecase.Services, sites usecase.Sites, admin Admin) int {
	root := &cobra.Command{
		Use:                        "envkit",
		Short:                      "Inspect local development services",
		Args:                       arguments(0, 0),
		RunE:                       func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
		SilenceErrors:              true,
		SilenceUsage:               true,
		SuggestionsMinimumDistance: 2,
		CompletionOptions:          cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	root.SetArgs(args)
	root.SetOut(out)
	root.SetErr(stderr)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	site := siteCommand(sites, services)
	site.AddCommand(siteSetup(sites, services, admin))
	root.AddCommand(modulesCommand(inventory), versionsCommand(inventory), installCommand(inventory), statusCommand(inventory), groupCommand(services), site, configCommand(services), caCommand(admin), hostsCommand(sites, admin), useCommand(services), envCommand(services), staticWorker(admin), dnsWorker(admin), mkcertCommand(services), tunnelCommand(admin.Tunnel), ftpCommand(admin.FTP), ftpWorker(admin), podmanCommand(admin.Podman), mcpCommand(inventory, services, sites, admin), dataCommand(services))
	root.AddCommand(devCommand(sites, services, admin), devWorker(admin))
	root.AddCommand(projectCommand(services, admin), projectWorker(services, admin))
	root.AddCommand(migrateCommand(services, sites, admin))
	root.AddCommand(logsCommand(services, admin))
	root.AddCommand(doctorCommand(services, sites, inventory, admin))
	root.AddCommand(bootCommand(sites, admin), bootPortCheck(admin))
	for _, action := range []string{"start", "stop", "restart"} {
		root.AddCommand(serviceCommand(action, services))
	}
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(stderr, err)
		if errors.As(err, new(usageError)) || errors.Is(err, domain.ErrUnknownModule) {
			return 2
		}
		return 1
	}
	return 0
}

func arguments(minimum, maximum int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < minimum || len(args) > maximum {
			return usageError{fmt.Errorf("usage: %s", cmd.UseLine())}
		}
		return nil
	}
}

func writeJSON(out io.Writer, value any) error {
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func table(out io.Writer, headings string, rows func(io.Writer)) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, headings)
	rows(writer)
	return writer.Flush()
}
