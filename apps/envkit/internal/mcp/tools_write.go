package mcp

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type servicesArg struct {
	Targets []string `json:"targets" jsonschema:"modules to act on, each as <module> or <module>@<version>"`
	Port    uint16   `json:"port,omitempty" jsonschema:"port override; only with a single target, and not for stop"`
}

type groupArg struct {
	Name string `json:"name" jsonschema:"startup group name"`
}

type siteArg struct {
	Domain       string   `json:"domain" jsonschema:"site hostname, such as app.test"`
	DocumentRoot string   `json:"document_root" jsonschema:"absolute path served as the web root"`
	Aliases      []string `json:"aliases,omitempty" jsonschema:"additional hostnames"`
	Server       string   `json:"server,omitempty" jsonschema:"web server module; default nginx"`
	PHP          string   `json:"php,omitempty" jsonschema:"PHP-FPM major.minor to use, such as 8.3"`
	TLS          bool     `json:"tls,omitempty" jsonschema:"serve HTTPS too"`
	CA           string   `json:"ca,omitempty" jsonschema:"certificate authority for TLS: envkit (default) or mkcert"`
}

type siteName struct {
	Domain string `json:"domain" jsonschema:"site hostname to remove"`
}

type setArg struct {
	Key   string `json:"key" jsonschema:"config key such as nginx.port"`
	Value string `json:"value" jsonschema:"new value, as typed on the command line"`
}

type containerArg struct {
	Name    string `json:"name" jsonschema:"container name or ID"`
	Machine string `json:"machine,omitempty" jsonschema:"podman machine; omit for podman's default connection"`
}

func addWriteTools(s *sdk.Server, d Deps) {
	tool := func(name, description string, destructive bool) *sdk.Tool {
		return &sdk.Tool{Name: name, Description: description, Annotations: changes(destructive)}
	}
	for _, action := range []string{"start", "stop", "restart"} {
		sdk.AddTool(s, tool("service_"+action, strings.ToUpper(action[:1])+action[1:]+" envkit services; reports each target's outcome", action != "start"),
			handler(func(ctx context.Context, in servicesArg) (any, error) {
				if len(in.Targets) == 0 || (in.Port != 0 && (len(in.Targets) != 1 || action == "stop")) {
					return nil, fmt.Errorf("give one or more targets, and a port only for a single start or restart")
				}
				return d.Services.Run(ctx, action, in.Targets, in.Port)
			}))
	}
	for _, op := range []struct{ name, action, description string }{
		{"group_up", "start", "Start group members in order and stop on the first failure"},
		{"group_down", "stop", "Stop group members in reverse order"},
	} {
		sdk.AddTool(s, tool(op.name, op.description, op.action == "stop"),
			handler(func(ctx context.Context, in groupArg) (any, error) {
				return d.Services.RunGroup(ctx, op.action, in.Name)
			}))
	}
	sdk.AddTool(s, tool("site_add", "Add or replace a site; restart its web server to apply", false),
		handler(func(ctx context.Context, in siteArg) (any, error) {
			aliases := make([]string, len(in.Aliases))
			for i, alias := range in.Aliases {
				aliases[i] = strings.ToLower(alias)
			}
			return nil, d.Sites.Add(ctx, domain.Site{Domain: strings.ToLower(in.Domain), DocumentRoot: in.DocumentRoot,
				Aliases: aliases, Server: in.Server, PHP: domain.Version(in.PHP), TLS: in.TLS, CA: in.CA})
		}))
	sdk.AddTool(s, tool("site_remove", "Remove a site from envkit's config; its files are kept", true),
		handler(func(ctx context.Context, in siteName) (any, error) { return nil, d.Sites.Remove(ctx, in.Domain) }))
	sdk.AddTool(s, tool("config_set", "Change a envkit config value; restart the service to apply", false),
		handler(func(ctx context.Context, in setArg) (any, error) {
			return nil, d.Services.SetConfig(ctx, in.Key, in.Value)
		}))
	for _, action := range []string{"start", "stop"} {
		sdk.AddTool(s, tool("podman_container_"+action, strings.ToUpper(action[:1])+action[1:]+" a Podman container", action == "stop"),
			handler(func(ctx context.Context, in containerArg) (any, error) {
				var out bytes.Buffer
				err := d.Podman.Container(ctx, in.Machine, action, in.Name, &out)
				return map[string]string{"output": strings.TrimSpace(out.String())}, err
			}))
	}
}
