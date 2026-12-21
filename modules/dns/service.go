// Package dns describes envkit's native resolver: site hostnames answer with
// loopback, everything else is forwarded upstream.
package dns

import (
	"encoding/json"
	"path/filepath"
	"slices"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "envkit", DefaultPort: defaultPort, Hosts: true, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	config := filepath.Join(in.Paths.Server, "dns.json")
	records := make(map[string]string, len(in.Hosts))
	for _, host := range in.Hosts {
		records[host] = siteAddress
	}
	data, err := json.MarshalIndent(domain.DNSConfig{
		Port: in.Port, Records: records, Upstreams: slices.Clone(upstreams),
		RecordsFile: filepath.Join(in.Paths.Server, "records.hosts"), SystemHosts: true,
	}, "", "  ")
	if err != nil {
		return domain.ServicePlan{}, err
	}
	return domain.ServicePlan{
		Process:    domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["envkit"], Marker: config, Args: []string{WorkerCommand, config}},
		Port:       domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		ExtraPorts: []domain.PortSpec{{Network: "udp4", Host: "127.0.0.1", Port: in.Port}},
		Stop:       domain.Terminate,
		Files:      []domain.ManagedFile{{Path: config, Data: append([]byte(domain.ManagedHeader), data...)}},
	}, nil
}
