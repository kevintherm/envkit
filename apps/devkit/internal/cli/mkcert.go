package cli

import (
	"fmt"

	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func mkcertCommand(services usecase.Services) *cobra.Command {
	root := &cobra.Command{Use: "mkcert", Short: "Use mkcert for site certificates (site add --tls --ca mkcert)"}
	root.AddCommand(&cobra.Command{
		Use: "caroot", Short: "Print the mkcert root directory; run `mkcert -install` to trust it", Args: arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := services.MkcertRoot(cmd.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), dir)
			return err
		},
	})
	return root
}
