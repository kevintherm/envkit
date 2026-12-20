package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func containersCommand(podman usecase.Podman) *cobra.Command {
	var machine string
	var jsonList bool
	cmd := &cobra.Command{Use: "ps", Short: "List containers", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		rows, err := podman.Containers(cmd.Context(), machine)
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), rows)
		}
		return table(cmd.OutOrStdout(), "ID\tNAMES\tIMAGE\tSTATE\tPORTS", func(out io.Writer) {
			for _, c := range rows {
				var ports []string
				for _, p := range c.Ports {
					ports = append(ports, fmt.Sprintf("%d->%d/%s", p.Host, p.Container, p.Protocol))
				}
				fmt.Fprintf(out, "%.12s\t%s\t%s\t%s\t%s\n", c.ID, strings.Join(c.Names, ","), c.Image, c.State, strings.Join(ports, ","))
			}
		})
	}}
	cmd.Flags().StringVar(&machine, "machine", "", "Podman machine (default: podman's default connection)")
	cmd.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	return cmd
}

func containerCommand(podman usecase.Podman) *cobra.Command {
	root := &cobra.Command{Use: "container", Short: "Start, stop or remove a container"}
	for _, action := range []string{"start", "stop", "rm"} {
		root.AddCommand(podmanAction("container", action, func(cmd *cobra.Command, name, machine string) error {
			return podman.Container(cmd.Context(), machine, action, name, cmd.OutOrStdout())
		}))
	}
	return root
}

func imagesCommand(podman usecase.Podman) *cobra.Command {
	var machine string
	var jsonList bool
	cmd := &cobra.Command{Use: "images", Short: "List images", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		rows, err := podman.Images(cmd.Context(), machine)
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), rows)
		}
		return table(cmd.OutOrStdout(), "ID\tNAMES\tSIZE (MB)\tCREATED", func(out io.Writer) {
			for _, img := range rows {
				fmt.Fprintf(out, "%.12s\t%s\t%.1f\t%s\n", img.ID, strings.Join(img.Names, ","), float64(img.Size)/1e6, img.Created)
			}
		})
	}}
	cmd.Flags().StringVar(&machine, "machine", "", "Podman machine (default: podman's default connection)")
	cmd.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	return cmd
}

// imageCommand builds `pull <image>` and `rmi <image> --yes`.
func imageCommand(podman usecase.Podman, verb string) *cobra.Command {
	action := map[string]string{"pull": "pull", "rmi": "rm"}[verb]
	return podmanAction("image", verb, func(cmd *cobra.Command, ref, machine string) error {
		return podman.Image(cmd.Context(), machine, action, ref, cmd.OutOrStdout())
	})
}
