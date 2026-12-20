package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func envCommand(services usecase.Services) *cobra.Command {
	var jsonOutput bool
	cmd := &cobra.Command{Use: "env [module]", Short: "Print a selected runtime environment", Args: arguments(0, 1), RunE: func(cmd *cobra.Command, args []string) error {
		name := "php"
		if len(args) != 0 {
			name = args[0]
		}
		env, err := services.RuntimeEnvironment(cmd.Context(), name)
		if err != nil {
			return err
		}
		if jsonOutput {
			return writeJSON(cmd.OutOrStdout(), env)
		}
		keys := make([]string, 0, len(env.Vars))
		for key := range env.Vars {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "export %s=%s\n", key, shellQuote(env.Vars[key])); err != nil {
				return err
			}
		}
		_, err = fmt.Fprintf(cmd.OutOrStdout(), "export PATH=%s:\"$PATH\"\n", shellQuote(env.BinDir))
		return err
	}}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}

func useCommand(services usecase.Services) *cobra.Command {
	return &cobra.Command{Use: "use <module> <version>", Short: "Select an installed version", Args: arguments(2, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return services.SetConfig(cmd.Context(), args[0]+".version", args[1])
		}}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
