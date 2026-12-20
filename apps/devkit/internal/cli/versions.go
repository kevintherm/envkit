package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func versionsCommand(inventory usecase.Inventory) *cobra.Command {
	var jsonOutput, online bool
	cmd := &cobra.Command{
		Use:   "versions <module>",
		Short: "List installed versions or query the online catalog",
		Args:  arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if online {
				releases, err := inventory.Online(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				if jsonOutput {
					return writeJSON(out, releases)
				}
				return table(out, "VERSION\tURL", func(out io.Writer) {
					for _, release := range releases {
						fmt.Fprintf(out, "%s\t%s\n", release.Version, release.URL)
					}
				})
			}
			installs, err := inventory.Installed(cmd.Context(), args[0])
			if err != nil && len(installs) == 0 {
				return err
			}
			if jsonOutput {
				return errors.Join(err, writeJSON(out, installs))
			}
			return errors.Join(err, table(out, "VERSION\tSOURCE\tROOT", func(out io.Writer) {
				for _, install := range installs {
					version := string(install.Version)
					if version == "" {
						version = "-"
					}
					fmt.Fprintf(out, "%s\t%s\t%s\n", version, install.Source, install.Root)
				}
			}))
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	cmd.Flags().BoolVar(&online, "online", false, "Query the online catalog")
	return cmd
}
