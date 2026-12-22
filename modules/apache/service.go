package apache

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "httpd", DefaultPort: 8081, TLSPort: 8444, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	paths := in.Paths
	config := filepath.Join(paths.Server, "httpd.conf")
	library := in.Install.Library
	if library == "" {
		library = filepath.Join(in.Install.Root, "modules")
	}
	if err := validatePaths(paths.Server, paths.Run, paths.PID, paths.WWW, library); err != nil {
		return domain.ServicePlan{}, err
	}
	p := domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["httpd"], Marker: config,
			Args: []string{"-d", paths.Server, "-f", config, "-DFOREGROUND"}},
		Stop: domain.Terminate, Port: loopback(in.Port),
		Dirs: []string{paths.Server, paths.WWW}, NativeFiles: []string{paths.PID},
	}
	var out strings.Builder
	out.WriteString(domain.ManagedHeader)
	for _, mod := range []string{"mpm_event", "unixd", "authz_core", "dir", "mime"} {
		loadModule(&out, library, mod)
	}
	tls, php, proxy, redirect := false, false, false, false
	for _, site := range in.Sites {
		tls = tls || site.TLS
		php = php || site.PHP != ""
		proxy = proxy || len(site.Routes()) != 0
		redirect = redirect || site.Dev != nil && site.Dev.RedirectHTTPS
	}
	if php || proxy {
		loadModule(&out, library, "proxy")
	}
	if proxy {
		loadModule(&out, library, "proxy_http")
		loadModule(&out, library, "headers")
	}
	if redirect {
		loadModule(&out, library, "alias")
	}
	if php {
		loadModule(&out, library, "proxy_fcgi")
	}
	if tls {
		if in.Port == in.TLSPort || in.TLSPort == 0 {
			return domain.ServicePlan{}, fmt.Errorf("invalid Apache TLS port")
		}
		loadModule(&out, library, "ssl")
		p.ExtraPorts = []domain.PortSpec{loopback(in.TLSPort)}
		fmt.Fprintf(&out, "Listen 127.0.0.1:%d https\n", in.TLSPort)
	}
	fmt.Fprintf(&out, `ServerRoot "%s"
DefaultRuntimeDir "%s"
PidFile "%s"
ServerName localhost
Listen 127.0.0.1:%d
ErrorLog /dev/stderr
TypesConfig "%s"
AddType text/html .html .htm
AddType text/css .css
AddType text/javascript .js
AddType application/json .json
<Directory />
    Require all denied
    AllowOverride None
</Directory>
`, paths.Server, paths.Run, paths.PID, in.Port, filepath.Join(paths.Server, "mime.types"))
	if err := vhost(&out, domain.SiteBinding{Site: domain.Site{Domain: "localhost", DocumentRoot: paths.WWW}}, in.Port, false); err != nil {
		return domain.ServicePlan{}, err
	}
	for _, site := range in.Sites {
		if err := vhost(&out, site, in.Port, false); err != nil {
			return domain.ServicePlan{}, err
		}
		if site.TLS {
			if err := vhost(&out, site, in.TLSPort, true); err != nil {
				return domain.ServicePlan{}, err
			}
		}
	}
	p.Files = []domain.ManagedFile{
		{Path: config, Data: []byte(out.String())},
		{Path: filepath.Join(paths.Server, "mime.types"), Data: []byte(domain.ManagedHeader)},
	}
	return p, nil
}

func loadModule(out *strings.Builder, dir, name string) {
	fmt.Fprintf(out, "<IfModule !%[1]s_module>\n    LoadModule %[1]s_module \"%[2]s\"\n</IfModule>\n",
		name, filepath.Join(dir, "mod_"+name+".so"))
}

func loopback(port uint16) domain.PortSpec {
	return domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: port}
}

func validatePaths(paths ...string) error {
	for _, path := range paths {
		if strings.ContainsAny(path, "$\r\n\x00\"\\") {
			return fmt.Errorf("unsupported Apache path %q", path)
		}
	}
	return nil
}
