package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/core/usecase"
	"github.com/spf13/cobra"
)

func siteCommand(sites usecase.Sites, services usecase.Services) *cobra.Command {
	root := &cobra.Command{Use: "site", Short: "Manage virtual hosts"}
	var php, server, authority string
	var tls, replace bool
	var aliases []string
	var proxies []string
	add := &cobra.Command{
		Use: "add <domain> <document-root>", Args: arguments(2, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			for i := range aliases {
				aliases[i] = strings.ToLower(aliases[i])
			}
			site := domain.Site{Domain: strings.ToLower(args[0]), DocumentRoot: args[1], Aliases: aliases, Server: server, PHP: domain.Version(php), TLS: tls, CA: authority}
			for _, value := range proxies {
				path, upstream, ok := strings.Cut(value, "=")
				if !ok {
					return usageError{fmt.Errorf("proxy rules use <path>=<upstream>")}
				}
				site.Proxy = append(site.Proxy, domain.ProxyRule{Path: domain.NormalizeBackendPath(path), Upstream: strings.TrimSuffix(upstream, "/")})
			}
			if replace {
				return sites.ReplaceSite(cmd.Context(), site)
			}
			return sites.Add(cmd.Context(), site)
		},
	}
	add.Flags().StringVar(&server, "server", "", "Web server for the site (default nginx)")
	add.Flags().StringVar(&php, "php", "", "Use PHP-FPM major.minor")
	add.Flags().BoolVar(&tls, "tls", false, "Enable HTTPS with the local CA")
	add.Flags().StringVar(&authority, "ca", "", "Certificate authority for --tls: envkit (default) or mkcert")
	add.Flags().StringSliceVar(&aliases, "alias", nil, "Additional hostnames")
	add.Flags().StringArrayVar(&proxies, "proxy", nil, "Map a path prefix to an HTTP origin (repeatable)")
	add.Flags().BoolVar(&replace, "replace", false, "Replace an existing static or PHP site")
	var jsonList bool
	list := &cobra.Command{Use: "list", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		rows, err := sites.List(cmd.Context())
		if err != nil {
			return err
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), rows)
		}
		return table(cmd.OutOrStdout(), "DOMAIN\tSERVER\tROOT\tPHP\tTLS\tCA", func(out io.Writer) {
			for _, row := range rows {
				ca := "-"
				if row.TLS {
					ca = row.CA
					if ca == "" {
						ca = domain.CAEnvkit
					}
				}
				root := row.DocumentRoot
				if row.Dev != nil {
					root = "dev: " + row.Dev.Frontend + " + " + row.Dev.Backend
				}
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%t\t%s\n", row.Domain, row.WebServer(), root, row.PHP, row.TLS, ca)
			}
		})
	}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	var yes bool
	rm := &cobra.Command{Use: "rm <domain>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		if !yes {
			return usageError{fmt.Errorf("pass --yes to remove site %q", args[0])}
		}
		return sites.Remove(cmd.Context(), strings.ToLower(args[0]))
	}}
	rm.Flags().BoolVar(&yes, "yes", false, "Confirm removal")
	var jsonImport bool
	imp := &cobra.Command{Use: "import-flyenv", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		results, err := sites.Import(cmd.Context())
		offerDataImport(cmd, services)
		return serviceResults(cmd, results, err, jsonImport)
	}}
	imp.Flags().BoolVar(&jsonImport, "json", false, "Print JSON")
	root.AddCommand(add, list, rm, imp)
	return root
}
