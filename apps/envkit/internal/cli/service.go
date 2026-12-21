package cli

import (
	"errors"
	"fmt"
	"github.com/kevintherm/envkit/core/domain"
	"io"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func serviceCommand(action string, services usecase.Services) *cobra.Command {
	var port uint16
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   action + " <module>[@version]...",
		Short: action + " services managed by envkit",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("port") && (len(args) != 1 || port == 0) {
				return usageError{fmt.Errorf("--port requires one service and a nonzero port")}
			}
			results, err := services.Run(cmd.Context(), action, args, port)
			return serviceResults(cmd, results, err, jsonOutput)
		},
	}
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return usageError{fmt.Errorf("usage: %s", cmd.UseLine())}
		}
		return nil
	}
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	if action != "stop" {
		cmd.Flags().Uint16Var(&port, "port", 0, "Override the port for this start")
	}
	return cmd
}

func serviceResults(cmd *cobra.Command, results []domain.ServiceResult, err error, jsonOutput bool) error {
	if results == nil && err != nil {
		return err
	}
	var outputErr error
	if jsonOutput {
		outputErr = writeJSON(cmd.OutOrStdout(), results)
	} else {
		outputErr = table(cmd.OutOrStdout(), "TARGET\tINSTANCE\tOUTCOME", func(out io.Writer) {
			for _, result := range results {
				fmt.Fprintf(out, "%s\t%s\t%s\n", result.Target, result.ID, result.State)
			}
		})
	}
	if err != nil {
		// After running the batch, unknown targets count as operation errors.
		err = fmt.Errorf("%v", err)
	}
	return errors.Join(err, outputErr)
}
