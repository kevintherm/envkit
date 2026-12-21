package cli

import (
	"fmt"
	"io"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func modulesCommand(inventory usecase.Inventory) *cobra.Command {
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "modules",
		Short: "List modules with discovery support",
		Args:  arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			modules := inventory.Modules()
			if jsonOutput {
				return writeJSON(cmd.OutOrStdout(), modules)
			}
			return table(cmd.OutOrStdout(), "MODULE\tKIND\tPHASE", func(out io.Writer) {
				for _, m := range modules {
					fmt.Fprintf(out, "%s\t%s\tP%d\n", m.Name, m.Kind, m.Phase)
				}
			})
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}
