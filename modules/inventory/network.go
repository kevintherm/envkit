package inventory

import (
	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/modules/cloudflaretunnel"
	"github.com/kevintherm/envkit/modules/dns"
	"github.com/kevintherm/envkit/modules/numa"
)

// network lists the P4 modules. FlyEnv installs these tools as
// app/<name>/<version>/<binary>, hence NestedApps.
func network(executable string) []boundary.Module {
	cloudflared := map[string][]string{"cloudflared": {"bin/cloudflared", "cloudflared"}}
	return []boundary.Module{
		{Name: "mkcert", Kind: "tool", Phase: 4, Runtime: "mkcert", NestedApps: true, Formula: "mkcert", Catalog: "mkcert",
			Bins: map[string][]string{"mkcert": {"bin/mkcert", "mkcert"}}},
		{Name: "dns", Service: dns.Service(), Kind: "service", Phase: 4, Builtin: executable},
		{Name: "numa", Service: numa.Service(), Kind: "service", Phase: 4, NestedApps: true, Formula: "numa", Catalog: "numa",
			Bins: map[string][]string{"numa": {"bin/numa", "numa"}}},
		{Name: "cloudflared", Kind: "tool", Phase: 4, Runtime: "cloudflared", NestedApps: true, Formula: "cloudflared",
			Catalog: "cloudflare-tunnel", Bins: cloudflared},
		{Name: "cloudflare-tunnel", Service: cloudflaretunnel.Service(), Kind: "service", Phase: 4, NestedApps: true,
			AppDir: "cloudflared", Formula: "cloudflared", Catalog: "cloudflare-tunnel", Bins: cloudflared},
	}
}
