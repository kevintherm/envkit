package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

func tunnelCommand(tunnel usecase.Tunnel) *cobra.Command {
	root := &cobra.Command{Use: "tunnel", Short: "Configure the Cloudflare tunnel (start it with `devkit start cloudflare-tunnel`)"}
	account := &cobra.Command{Use: "account <account-id>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		return tunnel.SetAccount(cmd.Context(), args[0])
	}}
	token := &cobra.Command{Use: "token", Short: "Manage the Cloudflare API token"}
	token.AddCommand(&cobra.Command{
		Use: "set", Short: "Read the API token from stdin and store it in the system keychain", Args: arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// stdin keeps the token out of shell history and the process list.
			line, err := bufio.NewReader(io.LimitReader(cmd.InOrStdin(), 4096)).ReadString('\n')
			if err != nil && err != io.EOF {
				return err
			}
			return tunnel.SetToken(cmd.Context(), line)
		},
	})
	var jsonZones bool
	zones := &cobra.Command{Use: "zones", Short: "List zones the token can access", Args: arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			rows, err := tunnel.Zones(cmd.Context())
			if err != nil {
				return err
			}
			if jsonZones {
				return writeJSON(cmd.OutOrStdout(), rows)
			}
			return table(cmd.OutOrStdout(), "ZONE\tID", func(out io.Writer) {
				for _, z := range rows {
					fmt.Fprintf(out, "%s\t%s\n", z.Name, z.ID)
				}
			})
		}}
	zones.Flags().BoolVar(&jsonZones, "json", false, "Print JSON")
	root.AddCommand(account, token, zones, routeCommand(tunnel))
	return root
}

func routeCommand(tunnel usecase.Tunnel) *cobra.Command {
	root := &cobra.Command{Use: "route", Short: "Map public hostnames to local services"}
	var hostHeader string
	add := &cobra.Command{Use: "add <public-hostname> <local-url>", Args: arguments(2, 2), RunE: func(cmd *cobra.Command, args []string) error {
		return tunnel.AddRoute(cmd.Context(), domain.TunnelRoute{Hostname: args[0], Service: args[1], HostHeader: strings.ToLower(hostHeader)})
	}}
	add.Flags().StringVar(&hostHeader, "host-header", "", "Host header sent to the origin, such as a devkit site domain")
	rm := &cobra.Command{Use: "rm <public-hostname>", Short: "Remove a route (its Cloudflare DNS record is kept)", Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error { return tunnel.RemoveRoute(cmd.Context(), args[0]) }}
	var jsonList bool
	list := &cobra.Command{Use: "list", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		settings, err := tunnel.Settings(cmd.Context())
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), settings)
		}
		return table(cmd.OutOrStdout(), "HOSTNAME\tSERVICE\tHOST HEADER", func(out io.Writer) {
			for _, r := range settings.Routes {
				fmt.Fprintf(out, "%s\t%s\t%s\n", r.Hostname, r.Service, r.HostHeader)
			}
		})
	}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	root.AddCommand(add, rm, list)
	return root
}
