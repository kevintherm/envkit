package nginx

import (
	"fmt"
	"strings"
)

const upgradeMap = `    map $http_upgrade $envkit_upgrade {
        default upgrade;
        '' close;
    }
`

func proxyLocation(config *strings.Builder, location, upstream string) {
	fmt.Fprintf(config, `        location %s {
            proxy_pass %s;
            proxy_http_version 1.1;
            proxy_set_header Host $http_host;
            proxy_set_header X-Forwarded-Proto $scheme;
            proxy_set_header X-Forwarded-For $remote_addr;
            proxy_set_header Upgrade $http_upgrade;
            proxy_set_header Connection $envkit_upgrade;
        }
`, location, upstream)
}
