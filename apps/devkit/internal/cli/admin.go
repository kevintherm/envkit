package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/usecase"
	"github.com/spf13/cobra"
)

type Admin struct {
	CA          boundary.CertificateAuthority
	Trust       func(context.Context) error
	SyncHosts   func(context.Context, []string) error
	ServeStatic func(context.Context, string) error
	ApplyHosts  func(context.Context, io.Reader) error
	ServeDNS    func(context.Context, string) error
	ServeFTP    func(context.Context, string) error
	Tunnel      usecase.Tunnel
	FTP         usecase.FTP
	Podman      usecase.Podman
	Secrets     boundary.SecretStore
	// NonInteractive marks a context whose privileged steps must not prompt.
	NonInteractive func(context.Context) context.Context
}

func caCommand(admin Admin) *cobra.Command {
	root := &cobra.Command{Use: "ca", Short: "Manage the local certificate authority"}
	root.AddCommand(
		&cobra.Command{Use: "init", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := admin.CA.Init(cmd.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
			return err
		}},
		&cobra.Command{Use: "trust", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
			return admin.Trust(cmd.Context())
		}},
	)
	return root
}

func hostsCommand(sites usecase.Sites, admin Admin) *cobra.Command {
	root := &cobra.Command{Use: "hosts", Short: "Update the devkit block in the system hosts file"}
	root.AddCommand(
		&cobra.Command{Use: "sync", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
			rows, err := sites.List(cmd.Context())
			if err != nil {
				return err
			}
			var names []string
			for _, row := range rows {
				names = append(names, row.Domain)
				names = append(names, row.Aliases...)
			}
			return admin.SyncHosts(cmd.Context(), names)
		}},
		&cobra.Command{Use: "apply-managed", Hidden: true, Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
			return admin.ApplyHosts(cmd.Context(), os.Stdin)
		}},
	)
	return root
}
