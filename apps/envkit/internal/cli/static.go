package cli

import (
	"github.com/kevintherm/envkit/modules/dns"
	"github.com/kevintherm/envkit/modules/httpserve"
	"github.com/spf13/cobra"
)

func staticWorker(admin Admin) *cobra.Command {
	return &cobra.Command{
		Use: httpserve.WorkerCommand + " <config>", Hidden: true, Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return admin.ServeStatic(cmd.Context(), args[0])
		},
	}
}

func dnsWorker(admin Admin) *cobra.Command {
	return &cobra.Command{
		Use: dns.WorkerCommand + " <config>", Hidden: true, Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return admin.ServeDNS(cmd.Context(), args[0])
		},
	}
}
