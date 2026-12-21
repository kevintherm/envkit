package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

// input resolves everything a module's Plan needs. It runs only for start and
// restart, after the instance lock is held.
func (s Services) input(ctx context.Context, module boundary.Module, settings settings, doc map[string]json.RawMessage,
	id domain.InstanceID, install domain.Install, port uint16) (domain.ServiceInput, error) {
	service := module.Service
	input := domain.ServiceInput{ID: id, Install: install, Paths: s.Files.Paths(id, dataKey(service, install.Version)), Port: port, Root: settings.Root}
	var err error
	if service.ProjectConfig {
		if input.Project, err = s.Files.ProjectConfig(ctx, input.Root); err != nil {
			return input, err
		}
	}
	if len(service.Ports) != 0 {
		input.Ports = maps.Clone(service.Ports)
		for name := range input.Ports {
			if custom := settings.Ports[name]; custom != 0 {
				input.Ports[name] = custom
			}
		}
	}
	if service.Hosts {
		sites, err := sitesFrom(doc["sites"])
		if err != nil {
			return input, err
		}
		for _, site := range sites {
			input.Hosts = append(input.Hosts, siteNames(site)...)
		}
		slices.Sort(input.Hosts)
		input.Hosts = slices.Compact(input.Hosts)
	}
	if service.TLSPort != 0 {
		input.TLSPort = settings.Ports["tls"]
		if input.TLSPort == 0 {
			input.TLSPort = service.TLSPort
		}
		if input.Sites, err = s.bindSites(ctx, module.Name, doc); err != nil {
			return input, err
		}
	}
	if service.FTPAccounts {
		if input.FTPAccounts, err = ftpAccounts(doc[ftpField]); err != nil {
			return input, err
		}
	}
	if provisioner := s.Provisioners[module.Name]; provisioner != nil {
		if input.Env, err = provisioner.Provision(ctx, input); err != nil {
			return input, fmt.Errorf("provision %s: %w", module.Name, err)
		}
	}
	return input, nil
}

// dataKey names an instance's data directory: major.minor, or the major
// version alone for MajorData services, so patch upgrades keep their data.
func dataKey(service *boundary.Service, v domain.Version) string {
	key := v.MajorMinor()
	if service != nil && service.MajorData {
		key, _, _ = strings.Cut(key, ".")
	}
	return key
}
