package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func doctorCommand(s usecase.Services, sites usecase.Sites, i usecase.Inventory, admin Admin) *cobra.Command {
	var module string
	var portless, jsonOutput bool
	cmd := &cobra.Command{Use: "doctor [site]", Short: "Check service discovery, port collisions, and local HTTPS", Args: arguments(0, 1), RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()
		if module != "" && len(args) > 0 {
			return usageError{fmt.Errorf("check a site or a module at a time")}
		}
		var checks []domain.Check
		if len(args) > 0 {
			name := strings.ToLower(args[0])
			site, err := sites.Find(ctx, name)
			if err != nil {
				return err
			}
			args := domain.SiteCheck{Name: name, TLS: site.TLS, DialAddress: "127.0.0.1"}
			for _, setting := range []struct {
				key  string
				into any
			}{{"hosts-address", &args.HostsAddress}, {webPortKey(site.TLS), &args.Port}} {
				value, err := s.ConfigValue(ctx, site.WebServer()+"."+setting.key)
				if err != nil {
					return err
				}
				if err := json.Unmarshal(value, setting.into); err != nil {
					return err
				}
			}
			if portless {
				args.DialAddress, args.Port = args.HostsAddress, 80
				if site.TLS {
					args.Port = 443
				}
			}
			if site.Dev != nil {
				args.Upstreams = site.Dev.Ports()
			}
			checks = admin.CheckSite(ctx, args)
		} else {
			rows, err := i.Status(ctx, module)
			if err != nil && len(rows) == 0 {
				return err
			}
			for _, row := range rows {
				check := domain.Check{Name: row.Module, OK: row.Error == "", Detail: fmt.Sprintf("%d installs", len(row.Installs))}
				if row.Error != "" {
					check.Detail = row.Error
				} else if module != "" {
					check.OK = len(row.Installs) > 0
					checks = append(checks, checkModulePort(cmd, s, row)...)
				}
				checks = append(checks, check)
			}
		}
		var failed error
		for _, check := range checks {
			if !check.OK {
				failed = fmt.Errorf("one or more checks failed")
				break
			}
		}
		if jsonOutput {
			return errors.Join(failed, writeJSON(cmd.OutOrStdout(), checks))
		}
		return errors.Join(failed, table(cmd.OutOrStdout(), "CHECK\tOK\tDETAIL", func(out io.Writer) {
			for _, check := range checks {
				fmt.Fprintf(out, "%s\t%t\t%s\n", check.Name, check.OK, check.Detail)
			}
		}))
	}}
	cmd.Flags().StringVar(&module, "module", "", "Diagnose one module and check its main TCP port if stopped")
	cmd.Flags().BoolVar(&portless, "portless", false, "Probe the site's public loopback port 80 or 443")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Print JSON")
	return cmd
}

func webPortKey(tls bool) string {
	if tls {
		return "ports.tls"
	}
	return "ports.main"
}

func checkModulePort(cmd *cobra.Command, s usecase.Services, row usecase.ModuleStatus) []domain.Check {
	for _, instance := range row.Instances {
		if instance.State == "running" {
			return []domain.Check{{Name: string(instance.Instance), OK: true, Detail: fmt.Sprintf("running as PID %d", instance.PID)}}
		}
	}
	value, err := s.ConfigValue(cmd.Context(), row.Module+".ports.main")
	var port uint16
	if err != nil || json.Unmarshal(value, &port) != nil || port == 0 {
		return nil
	}
	err = s.Ports.Check(cmd.Context(), domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: port})
	if err != nil {
		return []domain.Check{{Name: "main TCP port", Detail: err.Error()}}
	}
	return []domain.Check{{Name: "main TCP port", OK: true, Detail: fmt.Sprintf("%d is free", port)}}
}
