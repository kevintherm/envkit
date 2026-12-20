package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func statusCommand(inventory usecase.Inventory) *cobra.Command {
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "status [module]",
		Short: "Show discovered installs and devkit process state",
		Args:  arguments(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var module string
			if len(args) == 1 {
				module = args[0]
			}
			results, err := inventory.Status(cmd.Context(), module)
			if err != nil && len(results) == 0 {
				return err
			}
			if jsonOutput {
				return errors.Join(err, writeJSON(cmd.OutOrStdout(), results))
			}
			return errors.Join(err, table(cmd.OutOrStdout(), "MODULE\tINSTALLS\tINSTANCE\tSTATE\tPID", func(out io.Writer) {
				for _, row := range results {
					if len(row.Instances) == 0 {
						fmt.Fprintf(out, "%s\t%d\t-\t-\t-\n", row.Module, len(row.Installs))
					}
					for _, status := range row.Instances {
						pid := "-"
						if status.PID != 0 {
							pid = fmt.Sprint(status.PID)
						}
						fmt.Fprintf(out, "%s\t%d\t%s\t%s\t%s\n", row.Module, len(row.Installs), status.Instance, status.State, pid)
					}
				}
			}))
		},
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}
