package cli

import (
	"fmt"
	"io"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func groupCommand(services usecase.Services) *cobra.Command {
	root := &cobra.Command{Use: "group", Short: "Manage startup groups"}
	var jsonList bool
	list := &cobra.Command{Use: "list", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		groups, err := services.Groups(cmd.Context())
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), groups)
		}
		return table(cmd.OutOrStdout(), "GROUP\tSERVICES", func(out io.Writer) {
			for _, group := range groups {
				fmt.Fprintf(out, "%s\t%v\n", group.Name, group.Instances)
			}
		})
	}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	root.AddCommand(list)
	for _, action := range []string{"create", "add", "rm"} {
		var yes bool
		cmd := &cobra.Command{Use: action + " <name>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
			if action == "rm" && !yes {
				return usageError{fmt.Errorf("pass --yes to remove group %q", args[0])}
			}
			return services.EditGroup(cmd.Context(), action, args[0], args[1:])
		}}
		if action == "create" || action == "add" {
			cmd.Use += " <module>[@version]..."
			minimum := 1
			if action == "add" {
				minimum = 2
			}
			cmd.Args = arguments(minimum, int(^uint(0)>>1))
		} else {
			cmd.Flags().BoolVar(&yes, "yes", false, "Confirm removal")
		}
		root.AddCommand(cmd)
	}
	for _, op := range []struct{ name, action, summary string }{
		{"up", "start", "Start group members in order and stop on the first failure"},
		{"down", "stop", "Stop group members in reverse order"},
	} {
		var jsonOutput bool
		cmd := &cobra.Command{Use: op.name + " <name>", Short: op.summary, Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
			results, err := services.RunGroup(cmd.Context(), op.action, args[0])
			return serviceResults(cmd, results, err, jsonOutput)
		}}
		cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
		root.AddCommand(cmd)
	}
	return root
}
