package cli

import (
	"fmt"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func installCommand(inventory usecase.Inventory) *cobra.Command {
	var opts usecase.InstallOptions
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "install <module> [version]",
		Short: "Install a version from an archive or install a Homebrew formula",
		Long: "Install an exact version into envkit. When no published digest can be found, supply a trusted --sha256. " +
			"Use --brew without a version to install the shared Homebrew formula.",
		Args: arguments(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			version := ""
			if len(args) == 2 {
				version = args[1]
			} else if !opts.Brew {
				return usageError{fmt.Errorf("specify an exact version or use --brew")}
			}
			opts.Progress = cmd.ErrOrStderr()
			result, err := inventory.Install(cmd.Context(), args[0], version, opts)
			if err != nil {
				return err
			}
			if jsonOutput {
				return writeJSON(cmd.OutOrStdout(), result)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s %s available at %s (%s)\n", result.Module, result.Version, result.Root, result.Source)
			return err
		},
	}
	cmd.Flags().BoolVar(&opts.Brew, "brew", false, "Install the formula through Homebrew into its shared prefix")
	cmd.Flags().StringVar(&opts.URL, "url", "", "Override the catalog with a trusted HTTPS download URL")
	cmd.Flags().StringSliceVar(&opts.SHA256, "sha256", nil, "Published SHA-256 (PHP catalog order: FPM, CLI)")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}
