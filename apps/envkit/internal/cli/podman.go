package cli

import (
	"fmt"
	"io"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func podmanCommand(podman usecase.Podman) *cobra.Command {
	root := &cobra.Command{Use: "podman", Short: "Manage Podman machines, containers and images"}
	root.AddCommand(machineCommand(podman), containersCommand(podman), containerCommand(podman),
		imagesCommand(podman), imageCommand(podman, "pull"), imageCommand(podman, "rmi"))
	return root
}

func machineCommand(podman usecase.Podman) *cobra.Command {
	root := &cobra.Command{Use: "machine", Short: "Manage Podman virtual machines"}
	var jsonList bool
	list := &cobra.Command{Use: "list", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		machines, err := podman.Machines(cmd.Context())
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), machines)
		}
		return table(cmd.OutOrStdout(), "MACHINE\tDEFAULT\tSTATE\tCPUS\tMEMORY\tDISK", func(out io.Writer) {
			for _, m := range machines {
				state := map[bool]string{true: "running", false: "stopped"}[m.Running]
				if m.Starting {
					state = "starting"
				}
				fmt.Fprintf(out, "%s\t%t\t%s\t%d\t%s\t%s\n", m.Name, m.Default, state, m.CPUs, m.Memory, m.DiskSize)
			}
		})
	}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	var spec domain.PodmanMachineInit
	initCmd := &cobra.Command{Use: "init <name>", Short: "Create a machine (downloads the machine image)", Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			spec.Name = args[0]
			return podman.InitMachine(cmd.Context(), spec, cmd.OutOrStdout())
		}}
	initCmd.Flags().UintVar(&spec.CPUs, "cpus", 0, "CPUs (podman's default when 0)")
	initCmd.Flags().UintVar(&spec.MemoryMiB, "memory", 0, "Memory in MiB (podman's default when 0)")
	initCmd.Flags().UintVar(&spec.DiskGiB, "disk", 0, "Disk size in GiB (podman's default when 0)")
	initCmd.Flags().BoolVar(&spec.Rootful, "rootful", false, "Prefer rootful containers")
	initCmd.Flags().BoolVar(&spec.Now, "now", false, "Start the machine after creating it")
	root.AddCommand(list, initCmd)
	for _, action := range []string{"start", "stop", "rm"} {
		root.AddCommand(podmanAction("machine", action, func(cmd *cobra.Command, name, _ string) error {
			return podman.Machine(cmd.Context(), action, name, cmd.OutOrStdout())
		}))
	}
	return root
}

// podmanAction builds `<action> <name>`. rm needs --yes; container and image
// actions take --machine.
func podmanAction(kind, action string, run func(cmd *cobra.Command, name, machine string) error) *cobra.Command {
	var yes bool
	var machine string
	cmd := &cobra.Command{Use: action + " <" + kind + ">", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		if (action == "rm" || action == "rmi") && !yes {
			return usageError{fmt.Errorf("pass --yes to remove %s %q", kind, args[0])}
		}
		return run(cmd, args[0], machine)
	}}
	if action == "rm" || action == "rmi" {
		cmd.Flags().BoolVar(&yes, "yes", false, "Confirm removal")
	}
	if kind != "machine" {
		cmd.Flags().StringVar(&machine, "machine", "", "Podman machine (default: podman's default connection)")
	}
	return cmd
}
