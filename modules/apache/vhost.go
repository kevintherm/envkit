package apache

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func vhost(out *strings.Builder, site domain.SiteBinding, port uint16, tls bool) error {
	if err := site.Validate(); err != nil {
		return err
	}
	if err := validatePaths(site.DocumentRoot, site.Socket, site.PEM); err != nil {
		return err
	}
	fmt.Fprintf(out, "<VirtualHost 127.0.0.1:%d>\n    ServerName %s\n", port, site.Domain)
	if len(site.Aliases) != 0 {
		fmt.Fprintf(out, "    ServerAlias %s\n", strings.Join(site.Aliases, " "))
	}
	if tls {
		if site.PEM == "" {
			return fmt.Errorf("%s is missing its TLS certificate", site.Domain)
		}
		fmt.Fprintf(out, `    SSLEngine on
    SSLProtocol -all +TLSv1.2
    SSLCertificateFile "%[1]s"
    SSLCertificateKeyFile "%[1]s"
`, site.PEM)
	}
	if !tls && site.Dev != nil && site.Dev.RedirectHTTPS {
		fmt.Fprintf(out, "    Redirect 308 / https://%s/\n</VirtualHost>\n", site.Domain)
		return nil
	}
	if routes := site.Routes(); len(routes) != 0 {
		scheme := "http"
		if tls {
			scheme = "https"
		}
		fmt.Fprintf(out, "    ProxyPreserveHost On\n    RequestHeader set X-Forwarded-Proto %q\n", scheme)
		for _, rule := range routes {
			pattern := `^(/.*)$`
			if rule.Path != "/" {
				pattern = `^(` + regexp.QuoteMeta(rule.Path) + `(?:/.*)?)$`
			}
			fmt.Fprintf(out, "    ProxyPassMatch %q %q upgrade=websocket\n    ProxyPassReverse / %q\n", pattern, rule.Upstream+"$1", rule.Upstream+"/")
		}
	}
	if site.ProxiesAll() {
		out.WriteString("</VirtualHost>\n")
		return nil
	}
	fmt.Fprintf(out, `    DocumentRoot "%s"
    <LocationMatch "(^|/)\.">
        Require all denied
    </LocationMatch>
`, site.DocumentRoot)
	fmt.Fprintf(out, `    <Directory "%s">
        AllowOverride None
        Options None
        Require all granted
`, site.DocumentRoot)
	if site.PHP == "" {
		out.WriteString(`        DirectoryIndex index.html
        <FilesMatch "(?i)\.(php|phtml|phar)$">
            Require all denied
        </FilesMatch>
`)
	} else {
		if site.Socket == "" || strings.ContainsRune(site.Socket, '|') {
			return fmt.Errorf("%s has an invalid PHP-FPM socket", site.Domain)
		}
		fmt.Fprintf(out, `        DirectoryIndex index.php index.html
        FallbackResource /index.php
        <FilesMatch "(?i)\.php$">
            SetHandler "proxy:unix:%s|fcgi://localhost/"
        </FilesMatch>
        <FilesMatch "(?i)\.(phtml|phar)$">
            Require all denied
        </FilesMatch>
`, site.Socket)
	}
	out.WriteString("    </Directory>\n</VirtualHost>\n")
	return nil
}
