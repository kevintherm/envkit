// Package numa renders a loopback-only Numa configuration with zone records
// for every devkit site.
package numa

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "numa", DefaultPort: defaultPort, Ports: map[string]uint16{"api": apiPort},
		Hosts: true, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	api := in.Ports["api"]
	if api == 0 || api == in.Port {
		return domain.ServicePlan{}, fmt.Errorf("numa needs distinct DNS and API ports")
	}
	config := filepath.Join(in.Paths.Server, "numa.toml")
	var b strings.Builder
	b.WriteString(domain.ManagedHeader)
	fmt.Fprintf(&b, "[server]\nbind_addr = %s\napi_port = %d\napi_bind_addr = \"127.0.0.1\"\ndata_dir = %s\n\n",
		quote(fmt.Sprintf("127.0.0.1:%d", in.Port)), api, quote(in.Paths.Data))
	fmt.Fprintf(&b, "[upstream]\nmode = \"forward\"\naddress = [%s]\nfallback = [%s]\ntimeout_ms = 3000\n\n",
		quoteAll(upstreams), quote(fallback))
	// FlyEnv's default blocklist URL answers 403; see docs/findings/dns.md.
	b.WriteString("[blocking]\nenabled = false\n\n")
	for _, section := range []string{"proxy", "dot", "mobile", "lan"} {
		fmt.Fprintf(&b, "[%s]\nenabled = false\n\n", section)
	}
	for _, host := range in.Hosts {
		fmt.Fprintf(&b, "[[zones]]\ndomain = %s\nrecord_type = \"A\"\nvalue = %s\nttl = 60\n\n", quote(host), quote(siteAddress))
	}
	return domain.ServicePlan{
		// HOME keeps Numa's services.json under devkit state instead of ~/.config.
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["numa"], Marker: config, Args: []string{"-c", config},
			Env: map[string]string{"HOME": in.Paths.Server}},
		Port: domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: api},
		ExtraPorts: []domain.PortSpec{
			{Network: "udp4", Host: "127.0.0.1", Port: in.Port},
			{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		},
		Stop:  domain.Terminate,
		Dirs:  []string{in.Paths.Data},
		Files: []domain.ManagedFile{{Path: config, Data: []byte(b.String())}},
	}, nil
}

// quote emits a TOML basic string. JSON string escapes are valid TOML.
func quote(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

func quoteAll(items []string) string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = quote(item)
	}
	return strings.Join(out, ", ")
}
