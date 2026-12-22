package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func projectCommand(s usecase.Services, admin Admin) *cobra.Command {
	root := &cobra.Command{Use: "project", Short: "Manage local project commands and runtime profiles"}
	var envFile string
	var runtimes, ports []string
	var replace, jsonList, jsonEnv, jsonStatus bool
	add := &cobra.Command{Use: "add <name> <directory> [flags] -- <command> [args...]", Args: cobra.MinimumNArgs(3), RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.ArgsLenAtDash() != 2 {
			return usageError{fmt.Errorf("place the command after --")}
		}
		dir, err := filepath.Abs(args[1])
		if err != nil {
			return err
		}
		p := domain.Project{Name: args[0], Directory: dir, Command: args[2:], EnvFile: envFile, Runtimes: map[string]domain.Version{}}
		for _, value := range runtimes {
			name, version, ok := strings.Cut(value, "@")
			if !ok || p.Runtimes[name] != "" {
				return usageError{fmt.Errorf("expected one version per runtime as <runtime>@<version>")}
			}
			p.Runtimes[name] = domain.Version(version)
		}
		for _, value := range ports {
			port, err := strconv.ParseUint(value, 10, 16)
			if err != nil {
				return usageError{fmt.Errorf("invalid project port %q", value)}
			}
			p.Ports = append(p.Ports, uint16(port))
		}
		return s.AddProject(cmd.Context(), p, replace)
	}}
	add.Flags().StringArrayVar(&runtimes, "runtime", nil, "Bind a runtime version (repeatable)")
	add.Flags().StringArrayVar(&ports, "port", nil, "Check and wait for a loopback TCP port (repeatable)")
	add.Flags().StringVar(&envFile, "env-file", "", "Read environment assignments from this file")
	add.Flags().BoolVar(&replace, "replace", false, "Replace an existing project profile")
	list := &cobra.Command{Use: "list", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		rows, err := s.Projects(cmd.Context())
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), rows)
		}
		return table(cmd.OutOrStdout(), "PROJECT\tDIRECTORY", func(out io.Writer) {
			for _, p := range rows {
				fmt.Fprintf(out, "%s\t%s\n", p.Name, p.Directory)
			}
		})
	}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	run := &cobra.Command{Use: "run <name> [-- <command> [args...]]", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 1 && cmd.ArgsLenAtDash() != 1 {
			return usageError{fmt.Errorf("place the override command after --")}
		}
		return runProject(cmd, s, admin, args[0], args[1:], true)
	}}
	env := &cobra.Command{Use: "env <name>", Short: "Print the runtime exports for a project", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		p, err := s.Project(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		runtimes, err := s.ProjectRuntimes(cmd.Context(), p)
		if err != nil {
			return err
		}
		if jsonEnv {
			return writeJSON(cmd.OutOrStdout(), runtimes)
		}
		var dirs []string
		for _, runtime := range runtimes {
			dirs = append(dirs, shellQuote(runtime.BinDir))
			for _, key := range slices.Sorted(maps.Keys(runtime.Vars)) {
				fmt.Fprintf(cmd.OutOrStdout(), "export %s=%s\n", key, shellQuote(runtime.Vars[key]))
			}
		}
		if len(dirs) > 0 {
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "export PATH=%s:\"$PATH\"\n", strings.Join(dirs, ":"))
		}
		return err
	}}
	env.Flags().BoolVar(&jsonEnv, "json", false, "Print JSON")
	status := &cobra.Command{Use: "status <name>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		p, err := s.Project(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		state, err := s.Processes.Status(cmd.Context(), p.Instance())
		if err != nil {
			return err
		}
		if jsonStatus {
			return writeJSON(cmd.OutOrStdout(), state)
		}
		return table(cmd.OutOrStdout(), "PROJECT\tSTATE\tPID", func(out io.Writer) {
			fmt.Fprintf(out, "%s\t%s\t%d\n", p.Name, state.State, state.PID)
		})
	}}
	status.Flags().BoolVar(&jsonStatus, "json", false, "Print JSON")
	root.AddCommand(add, list, run, env, status)
	for _, action := range []string{"start", "stop", "restart"} {
		root.AddCommand(&cobra.Command{Use: action + " <name>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
			rows, err := s.Run(cmd.Context(), action, []string{domain.ProjectTarget + args[0]}, 0)
			return serviceResults(cmd, rows, err, false)
		}})
	}
	return root
}

func projectWorker(s usecase.Services, admin Admin) *cobra.Command {
	return &cobra.Command{Use: "project-worker", Hidden: true, Args: arguments(2, 2), RunE: func(cmd *cobra.Command, args []string) error {
		return runProject(cmd, s, admin, args[1], nil, false)
	}}
}

func runProject(cmd *cobra.Command, s usecase.Services, admin Admin, name string, command []string, probe bool) error {
	p, err := s.Project(cmd.Context(), name)
	if err != nil {
		return err
	}
	if len(command) != 0 {
		p.Command = command
	}
	env, err := s.ProjectRuntimes(cmd.Context(), p)
	if err != nil {
		return err
	}
	err = admin.RunProject(cmd.Context(), p, env, probe && len(command) == 0, cmd.OutOrStdout())
	if errors.Is(err, context.Canceled) && cmd.Context().Err() != nil {
		return nil
	}
	return err
}
