package cli

import (
	"crypto/rand"
	"fmt"

	"github.com/kevintherm/envkit/apps/envkit/internal/mcp"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

const mcpTokenKey = "mcp-token"

func mcpCommand(inventory usecase.Inventory, services usecase.Services, sites usecase.Sites, admin Admin) *cobra.Command {
	root := &cobra.Command{Use: "mcp", Short: "Serve envkit's tools to MCP clients"}
	var addr string
	var useHTTP bool
	serve := &cobra.Command{
		Use:   "serve",
		Short: "Serve over stdio (default), or over loopback HTTP with --http",
		Args:  arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			// MCP calls must never wait on a sudo prompt.
			ctx := cmd.Context()
			if admin.NonInteractive != nil {
				ctx = admin.NonInteractive(ctx)
			}
			server := mcp.New(mcp.Deps{Inventory: inventory, Services: services, Sites: sites, FTP: admin.FTP, Podman: admin.Podman}, "dev")
			if !useHTTP {
				return mcp.ServeStdio(ctx, server)
			}
			token, err := admin.Secrets.Get(ctx, mcpTokenKey)
			if err != nil || token == "" {
				return fmt.Errorf("no MCP token yet; run `envkit mcp token` to create one")
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "envkit MCP on http://%s/ (bearer token: `envkit mcp token`)\n", addr)
			return mcp.ServeHTTP(ctx, server, addr, token)
		},
	}
	serve.Flags().BoolVar(&useHTTP, "http", false, "Serve the streamable HTTP transport instead of stdio")
	serve.Flags().StringVar(&addr, "addr", mcp.DefaultAddr, "Loopback address for --http")
	var rotate bool
	token := &cobra.Command{
		Use:   "token",
		Short: "Print the bearer token for --http, creating it on first use",
		Args:  arguments(0, 0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			value, err := admin.Secrets.Get(cmd.Context(), mcpTokenKey)
			if rotate || err != nil || value == "" {
				value = rand.Text() + rand.Text()
				if err := admin.Secrets.Set(cmd.Context(), mcpTokenKey, value); err != nil {
					return err
				}
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), value)
			return err
		},
	}
	token.Flags().BoolVar(&rotate, "rotate", false, "Replace the token; connected clients must update theirs")
	root.AddCommand(serve, token)
	return root
}
