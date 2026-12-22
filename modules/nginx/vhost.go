package nginx

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func vhosts(sites []domain.SiteBinding, port, tlsPort uint16) (string, bool, error) {
	var config strings.Builder
	var tls bool
	for _, binding := range sites {
		if err := binding.Site.Validate(); err != nil {
			return "", false, err
		}
		for _, path := range []string{binding.Socket, binding.PEM} {
			if strings.ContainsAny(path, "$\r\n\x00") {
				return "", false, fmt.Errorf("unsupported nginx path %q", path)
			}
		}
		config.WriteString("    server {\n")
		fmt.Fprintf(&config, "        listen 127.0.0.1:%d;\n", port)
		if binding.TLS {
			if binding.PEM == "" || port == tlsPort {
				return "", false, fmt.Errorf("invalid TLS configuration for %s", binding.Domain)
			}
			tls = true
			fmt.Fprintf(&config, "        listen 127.0.0.1:%d ssl;\n", tlsPort)
			fmt.Fprintf(&config, "        ssl_certificate %[1]s;\n        ssl_certificate_key %[1]s;\n", strconv.Quote(binding.PEM))
			config.WriteString("        ssl_protocols TLSv1.2 TLSv1.3;\n")
		}
		fmt.Fprintf(&config, "        server_name %s;\n", strings.Join(append([]string{binding.Domain}, binding.Aliases...), " "))
		if binding.Dev != nil {
			if binding.Dev.RedirectHTTPS {
				fmt.Fprintf(&config, "        if ($scheme = http) { return 308 https://%s$request_uri; }\n", binding.Domain)
			}
			// The backend enforces its own upload limits.
			config.WriteString("        client_max_body_size 0;\n")
		}
		for _, rule := range binding.Routes() {
			if rule.Path == "/" {
				proxyLocation(&config, "/", rule.Upstream)
			} else {
				proxyLocation(&config, "= "+rule.Path, rule.Upstream)
				proxyLocation(&config, "^~ "+rule.Path+"/", rule.Upstream)
			}
		}
		if binding.ProxiesAll() {
			config.WriteString("    }\n")
			continue
		}
		fmt.Fprintf(&config, "        root %s;\n", strconv.Quote(binding.DocumentRoot))
		config.WriteString("        location ~ /\\. { return 404; }\n")
		if binding.PHP == "" {
			config.WriteString("        index index.html;\n        location ~ \\.php(?:/|$) { return 404; }\n        location / { try_files $uri $uri/ =404; }\n")
		} else {
			fmt.Fprintf(&config, phpLocation, strconv.Quote("unix:"+binding.Socket))
		}
		config.WriteString("    }\n")
	}
	return config.String(), tls, nil
}

const phpLocation = `        index index.php index.html;
        location / { try_files $uri $uri/ /index.php?$query_string; }
        location ~ \.php$ {
            try_files $uri =404;
            fastcgi_pass %s;
            fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
            fastcgi_param SCRIPT_NAME $fastcgi_script_name;
            fastcgi_param QUERY_STRING $query_string;
            fastcgi_param REQUEST_METHOD $request_method;
            fastcgi_param CONTENT_TYPE $content_type;
            fastcgi_param CONTENT_LENGTH $content_length;
            fastcgi_param REQUEST_URI $request_uri;
            fastcgi_param DOCUMENT_ROOT $document_root;
            fastcgi_param SERVER_PROTOCOL $server_protocol;
            fastcgi_param HTTPS $https if_not_empty;
            fastcgi_param REMOTE_ADDR $remote_addr;
            fastcgi_param SERVER_PORT $server_port;
            fastcgi_param SERVER_NAME $server_name;
            fastcgi_param REDIRECT_STATUS 200;
        }
`
