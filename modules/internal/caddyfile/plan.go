package caddyfile

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func Plan(in domain.ServiceInput, binary string, embedded bool) (domain.ServicePlan, error) {
	base := in.Paths.Server
	config := filepath.Join(base, "Caddyfile")
	p := domain.ServicePlan{
		Process: domain.ProcessSpec{
			ID: in.ID, Bin: in.Install.Bins[binary], Marker: config,
			Args: []string{"run", "--config", config, "--adapter", "caddyfile"},
			Env: map[string]string{
				"HOME": filepath.Join(base, "home"), "XDG_CONFIG_HOME": filepath.Join(base, "config"),
				"XDG_DATA_HOME": filepath.Join(base, "data"), "TMPDIR": filepath.Join(base, "tmp"),
			},
		},
		Port: loopback(in.Port), Dirs: []string{base, in.Paths.WWW}, Stop: domain.Terminate,
	}
	for _, dir := range p.Process.Env {
		p.Dirs = append(p.Dirs, dir)
	}
	var out strings.Builder
	out.WriteString(domain.ManagedHeader + "{\n\tadmin off\n\tauto_https off\n\tpersist_config off\n\tservers {\n\t\tprotocols h1 h2\n\t}\n")
	if embedded {
		out.WriteString("\tfrankenphp\n")
		ini := filepath.Join(base, "php.ini")
		scan := filepath.Join(base, "php-config")
		p.Process.Env["PHPRC"], p.Process.Env["PHP_INI_SCAN_DIR"] = ini, scan
		p.Dirs = append(p.Dirs, scan)
		tmp := p.Process.Env["TMPDIR"]
		if err := validatePath(tmp); err != nil {
			return domain.ServicePlan{}, err
		}
		data := fmt.Sprintf("%ssys_temp_dir = %[2]q\nupload_tmp_dir = %[2]q\nsession.save_path = %[2]q\n", domain.ManagedINIHeader, tmp)
		p.Files = append(p.Files, domain.ManagedFile{Path: ini, Data: []byte(data)})
	}
	out.WriteString("}\n")
	if err := block(&out, fmt.Sprintf("http://:%d", in.Port), domain.SiteBinding{Site: domain.Site{DocumentRoot: in.Paths.WWW}}, false, false); err != nil {
		return domain.ServicePlan{}, err
	}
	for _, site := range in.Sites {
		if err := site.Validate(); err != nil {
			return domain.ServicePlan{}, err
		}
		chosenPHP := site.Dev == nil && (embedded || site.PHP != "")
		if embedded && site.PHP != "" {
			return domain.ServicePlan{}, fmt.Errorf("%s specifies an external PHP runtime for FrankenPHP", site.Domain)
		}
		if !embedded && chosenPHP && site.Socket == "" {
			return domain.ServicePlan{}, fmt.Errorf("%s is missing a PHP-FPM socket", site.Domain)
		}
		if err := block(&out, addresses("http", site, in.Port), site, chosenPHP, false); err != nil {
			return domain.ServicePlan{}, err
		}
		if site.TLS {
			if site.PEM == "" || in.Port == in.TLSPort || in.TLSPort == 0 {
				return domain.ServicePlan{}, fmt.Errorf("invalid TLS configuration for %s", site.Domain)
			}
			p.ExtraPorts = []domain.PortSpec{loopback(in.TLSPort)}
			if err := block(&out, addresses("https", site, in.TLSPort), site, chosenPHP, true); err != nil {
				return domain.ServicePlan{}, err
			}
		}
	}
	p.Files = append([]domain.ManagedFile{{Path: config, Data: []byte(out.String())}}, p.Files...)
	return p, nil
}

func block(out *strings.Builder, labels string, site domain.SiteBinding, php, tls bool) error {
	root, socket, cert := site.DocumentRoot, site.Socket, site.PEM
	for _, path := range []string{root, socket, cert} {
		if err := validatePath(path); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "%s {\n\tbind 127.0.0.1\n", labels)
	if tls {
		fmt.Fprintf(out, "\ttls %[1]s %[1]s\n", strconv.Quote(cert))
	}
	if !tls && site.Dev != nil && site.Dev.RedirectHTTPS {
		fmt.Fprintf(out, "\tredir https://%s{uri} 308\n}\n", site.Domain)
		return nil
	}
	routes := site.Routes()
	if len(routes) != 0 {
		out.WriteString("\troute {\n")
		for i, rule := range routes {
			if rule.Path == "/" {
				fmt.Fprintf(out, "\t\treverse_proxy %s\n", rule.Upstream)
			} else {
				fmt.Fprintf(out, "\t\t@proxy%[1]d path %[2]s %[2]s/*\n\t\treverse_proxy @proxy%[1]d %[3]s\n", i, rule.Path, rule.Upstream)
			}
		}
		if !site.ProxiesAll() {
			defaults(out, root, socket, php)
		}
		out.WriteString("\t}\n")
	} else {
		defaults(out, root, socket, php)
	}
	out.WriteString("}\n")
	return nil
}

func defaults(out *strings.Builder, root, socket string, php bool) {
	fmt.Fprintf(out, "\troot * %s\n", strconv.Quote(root))
	out.WriteString("\t@private path_regexp private `(^|/)\\.`\n\trespond @private 404\n")
	if php {
		out.WriteString("\t@phpSource {\n\t\tpath_regexp source `(?i)\\.(php|phtml|phar)(?:/|$)`\n\t\tnot path_regexp canonical `\\.php(?:/|$)`\n\t}\n\trespond @phpSource 404\n")
	}
	switch {
	case php && socket != "":
		fmt.Fprintf(out, "\tphp_fastcgi %s\n\tfile_server\n", strconv.Quote("unix/"+socket))
	case php:
		out.WriteString("\tphp_server\n")
	default:
		out.WriteString("\t@php path_regexp php `(?i)\\.(php|phtml|phar)(?:/|$)`\n\trespond @php 404\n\tfile_server\n")
	}
}

func addresses(scheme string, site domain.SiteBinding, port uint16) string {
	var names []string
	for _, name := range append([]string{site.Domain}, site.Aliases...) {
		names = append(names, fmt.Sprintf("%s://%s:%d", scheme, name, port))
	}
	return strings.Join(names, ", ")
}

func validatePath(path string) error {
	if strings.ContainsAny(path, "{}$\"\\\n\r\x00") {
		return fmt.Errorf("unsupported Caddyfile path %q", path)
	}
	return nil
}

func loopback(port uint16) domain.PortSpec {
	return domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: port}
}
