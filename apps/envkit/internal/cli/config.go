package cli

import (
	"encoding/json"
	"fmt"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func configCommand(services usecase.Services) *cobra.Command {
	root := &cobra.Command{Use: "config", Short: "Read or set service configuration"}
	var jsonOutput bool
	get := &cobra.Command{Use: "get <module.key>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		value, err := services.ConfigValue(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		if jsonOutput {
			return writeJSON(cmd.OutOrStdout(), value)
		}
		var plain any
		if err := json.Unmarshal(value, &plain); err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), plain)
		return err
	}}
	get.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	set := &cobra.Command{Use: "set <module.key> <value>", Args: arguments(2, 2), RunE: func(cmd *cobra.Command, args []string) error {
		return services.SetConfig(cmd.Context(), args[0], args[1])
	}}
	root.AddCommand(get, set)
	return root
}
