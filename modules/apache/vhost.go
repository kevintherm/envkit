package apache

import (
	"fmt"
	"strings"

	"github.com/kevintherm/devkit/core/domain"
)

func vhost(out *strings.Builder, site domain.SiteBinding, port uint16, tls bool) error {
	if err := site.Validate(); err != nil {
		return err
	}
	if err := validatePaths(site.DocumentRoot, site.Socket, site.PEM); err != nil {
		return err
	}
	fmt.Fprintf(out, "<VirtualHost 127.0.0.1:%d>\n    ServerName %s\n    DocumentRoot \"%s\"\n", port, site.Domain, site.DocumentRoot)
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
