package cli

import (
	"fmt"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func logsCommand(s usecase.Services, admin Admin) *cobra.Command {
	var lines int
	var follow bool
	cmd := &cobra.Command{Use: "logs <module[@version]|project:name>", Short: "Read a service or project log", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		if lines < 0 || lines > 10000 {
			return usageError{fmt.Errorf("lines must be between 0 and 10000")}
		}
		id, err := s.LogInstance(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		if follow {
			return admin.FollowLog(cmd.Context(), id, lines, cmd.OutOrStdout())
		}
		if lines == 0 {
			return nil
		}
		log, err := s.Files.LogTail(cmd.Context(), id, lines)
		if log != "" {
			fmt.Fprintln(cmd.OutOrStdout(), log)
		}
		return err
	}}
	cmd.Flags().IntVarP(&lines, "lines", "n", 50, "Maximum recent lines")
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Stream appended log output")
	return cmd
}
