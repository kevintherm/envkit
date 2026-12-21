// Package dnsserve is the native resolver behind the dns module.
package dnsserve

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

// load reads the managed worker config. Like http-serve, it accepts only a
// file under ENVKIT_HOME that still carries the managed header.
func load(ctx context.Context, layout paths.Layout, config string) (domain.DNSConfig, error) {
	var cfg domain.DNSConfig
	state, err := layout.Open(ctx, false)
	if err != nil {
		return cfg, err
	}
	defer state.Close()
	name, err := filepath.Rel(layout.Root, config)
	if err != nil || !filepath.IsLocal(name) {
		return cfg, fmt.Errorf("dns config must be under ENVKIT_HOME")
	}
	data, err := state.ReadFile(name)
	if err != nil {
		return cfg, err
	}
	raw, ok := strings.CutPrefix(string(data), domain.ManagedHeader)
	if !ok {
		return cfg, fmt.Errorf("dns config is missing its managed header")
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, err
	}
	if cfg.Port < 1024 {
		return cfg, fmt.Errorf("dns worker requires an unprivileged port")
	}
	for i, upstream := range cfg.Upstreams {
		host, _, err := net.SplitHostPort(upstream)
		if err != nil || net.ParseIP(host) == nil {
			return cfg, fmt.Errorf("upstream %q must be ip:port", upstream)
		}
		cfg.Upstreams[i] = upstream
	}
	for name, ip := range cfg.Records {
		if net.ParseIP(ip) == nil {
			return cfg, fmt.Errorf("record %s has invalid address %q", name, ip)
		}
	}
	return cfg, nil
}
