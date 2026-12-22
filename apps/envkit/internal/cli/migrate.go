package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func migrateCommand(s usecase.Services, sites usecase.Sites, admin Admin) *cobra.Command {
	root := &cobra.Command{Use: "migrate", Short: "Preview or import workspace configuration"}
	var manifest string
	var apply, jsonOutput bool
	from := &cobra.Command{Use: "flyenv", Short: "Review or import FlyEnv sites, projects, and groups", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		var data domain.FlyEnvWorkspace
		if manifest != "" {
			var err error
			data, err = admin.ReadFlyEnvWorkspace(cmd.Context(), manifest)
			if err != nil {
				return err
			}
		}
		rows, err := s.MigrateFlyEnv(cmd.Context(), sites, data, apply)
		if jsonOutput {
			return errors.Join(err, writeJSON(cmd.OutOrStdout(), rows))
		}
		return errors.Join(err, table(cmd.OutOrStdout(), "KIND\tNAME\tSTATUS\tDETAIL", func(out io.Writer) {
			for _, row := range rows {
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", row.Kind, row.Name, row.Status, row.Detail)
			}
		}))
	}}
	from.Flags().BoolVar(&apply, "apply", false, "Import supported configuration after reviewing the preview")
	from.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	from.Flags().StringVar(&manifest, "manifest", "", "FlyEnv desktop export with projects and startup groups")
	root.AddCommand(from)
	return root
}
