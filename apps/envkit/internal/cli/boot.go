package cli

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func bootCommand(sites usecase.Sites, admin Admin) *cobra.Command {
	root := &cobra.Command{Use: "boot", Short: "Manage development site startup with systemd"}
	var options domain.BootOptions
	enable := &cobra.Command{Use: "enable <site>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		site, err := sites.Development(cmd.Context(), strings.ToLower(args[0]))
		if err != nil {
			return err
		}
		opts := options
		opts.Domain = site.Domain
		if opts.EnvFile != "" {
			if opts.EnvFile, err = filepath.Abs(opts.EnvFile); err != nil {
				return err
			}
		}
		return admin.ConfigureBoot(cmd.Context(), "enable", opts, cmd.OutOrStdout())
	}}
	enable.Flags().BoolVar(&options.Now, "now", false, "Also start the development site now")
	enable.Flags().BoolVar(&options.Linger, "linger", false, "Enable the user manager before login")
	enable.Flags().BoolVar(&options.Firewalld, "wait-firewalld", false, "Wait until firewalld is active")
	enable.Flags().Uint16Var(&options.WaitPort, "wait-port", 0, "Wait for a loopback TCP dependency")
	enable.Flags().StringVar(&options.EnvFile, "env-file", "", "Read application environment via systemd EnvironmentFile")
	var stop bool
	disable := &cobra.Command{Use: "disable <site>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		opts := domain.BootOptions{Domain: strings.ToLower(args[0]), Now: stop}
		return admin.ConfigureBoot(cmd.Context(), "disable", opts, cmd.OutOrStdout())
	}}
	disable.Flags().BoolVar(&stop, "now", false, "Also stop the development site now")
	root.AddCommand(enable, disable)
	return root
}

func bootPortCheck(admin Admin) *cobra.Command {
	return &cobra.Command{Use: "boot-check-port <port>", Hidden: true, Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		port, err := strconv.ParseUint(args[0], 10, 16)
		if err != nil || port == 0 {
			return fmt.Errorf("invalid dependency port")
		}
		return admin.WaitBootPort(cmd.Context(), uint16(port))
	}}
}
