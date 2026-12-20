package cli

import (
	"fmt"
	"io"

	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func dataCommand(services usecase.Services) *cobra.Command {
	root := &cobra.Command{Use: "data", Short: "Bring database data over from FlyEnv"}
	var jsonList bool
	list := &cobra.Command{Use: "list-flyenv", Short: "List FlyEnv MySQL and PostgreSQL data devkit can import", Args: arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			sources, err := services.FlyEnvDataSources(cmd.Context())
			if err != nil {
				return err
			}
			if jsonList {
				return writeJSON(cmd.OutOrStdout(), sources)
			}
			return table(cmd.OutOrStdout(), "MODULE\tVERSION\tDIRECTORY", func(out io.Writer) {
				for _, s := range sources {
					fmt.Fprintf(out, "%s\t%s\t%s\n", s.Module, s.Version, s.Dir)
				}
			})
		}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	var jsonImport bool
	imp := &cobra.Command{
		Use:   "import-flyenv <mysql|postgresql>",
		Short: "Copy FlyEnv's data for the selected version into devkit (FlyEnv's copy is only read)",
		Long: "Copies FlyEnv's data directory into devkit's empty data directory for the selected install.\n" +
			"Both servers must be stopped. Users and passwords stay as they were in FlyEnv.",
		Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(cmd.ErrOrStderr(), "Copying FlyEnv %s data...\n", args[0])
			result, err := services.ImportFlyEnvData(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if jsonImport {
				return writeJSON(cmd.OutOrStdout(), result)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Imported %s %s data from %s to %s.\nStart it with `devkit start %s`.\n",
				result.Module, result.Version, result.From, result.To, result.Module)
			return err
		},
	}
	imp.Flags().BoolVar(&jsonImport, "json", false, "Print JSON")
	root.AddCommand(list, imp)
	return root
}

// offerDataImport tells the user about FlyEnv data after a site import.
func offerDataImport(cmd *cobra.Command, services usecase.Services) {
	sources, err := services.FlyEnvDataSources(cmd.Context())
	if err != nil {
		return
	}
	for _, s := range sources {
		fmt.Fprintf(cmd.ErrOrStderr(), "FlyEnv also has %s %s data. Copy it with `devkit data import-flyenv %s`.\n",
			s.Module, s.Version, s.Module)
	}
}
