package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type Sites struct {
	Config   boundary.ConfigRepo
	Importer boundary.SiteImporter
	Registry boundary.Registry
}

func (s Sites) List(ctx context.Context) ([]domain.Site, error) {
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return nil, err
	}
	return sitesFrom(doc["sites"])
}

func sitesFrom(raw json.RawMessage) ([]domain.Site, error) {
	values, err := decodeField[domain.Site](raw)
	if err != nil {
		return nil, fmt.Errorf("decode sites: %w", err)
	}
	sites := make([]domain.Site, 0, len(values))
	for _, name := range slices.Sorted(maps.Keys(values)) {
		site := values[name]
		if err := site.Validate(); err != nil {
			return nil, err
		}
		sites = append(sites, site)
	}
	return sites, nil
}

func (s Sites) Add(ctx context.Context, site domain.Site) error {
	return s.put(ctx, site, false)
}

func (s Sites) ReplaceSite(ctx context.Context, site domain.Site) error {
	if site.Dev != nil {
		return fmt.Errorf("use dev init to update a development site")
	}
	return s.put(ctx, site, true)
}

// ReplaceDevelopment updates a registered development site in one config write.
func (s Sites) ReplaceDevelopment(ctx context.Context, site domain.Site) error {
	if site.Dev == nil {
		return fmt.Errorf("%s is not a development site", site.Domain)
	}
	return s.put(ctx, site, true)
}

func (s Sites) put(ctx context.Context, site domain.Site, replace bool) error {
	if err := s.validateSite(site); err != nil {
		return err
	}
	return updateField(ctx, s.Config, "sites", func(sites map[string]json.RawMessage) error {
		proposed := siteNames(site)
		if replace {
			var current domain.Site
			if err := json.Unmarshal(sites[site.Domain], &current); err != nil || (current.Dev == nil) != (site.Dev == nil) {
				if site.Dev != nil {
					return fmt.Errorf("unknown development site %q", site.Domain)
				}
				return fmt.Errorf("unknown static or PHP site %q", site.Domain)
			}
		}
		for name, value := range sites {
			if replace && name == site.Domain {
				continue
			}
			var existing domain.Site
			if err := json.Unmarshal(value, &existing); err != nil {
				return err
			}
			for _, name := range siteNames(existing) {
				if slices.Contains(proposed, name) {
					return fmt.Errorf("hostname %s is already assigned to %s", name, existing.Domain)
				}
			}
			if site.Dev != nil && existing.Dev != nil {
				for _, port := range site.Dev.Ports() {
					if slices.Contains(existing.Dev.Ports(), port) {
						return fmt.Errorf("development port %d is already assigned to %s", port, existing.Domain)
					}
				}
			}
		}
		data, err := json.Marshal(site)
		if err == nil {
			sites[site.Domain] = data
		}
		return err
	})
}

func (s Sites) validateSite(site domain.Site) error {
	if err := site.Validate(); err != nil {
		return err
	}
	server, err := s.Registry.Lookup(site.WebServer())
	if err != nil {
		return err
	}
	if server.Service == nil || server.Service.TLSPort == 0 {
		return fmt.Errorf("%s does not support virtual hosts", server.Name)
	}
	if server.Service.EmbeddedPHP && site.PHP != "" {
		return fmt.Errorf("%s uses its bundled PHP runtime; omit --php", server.Name)
	}
	return s.validateSiteServices(site.Services)
}

func siteNames(site domain.Site) []string {
	return append([]string{site.Domain}, site.Aliases...)
}

func (s Sites) Development(ctx context.Context, name string) (domain.Site, error) {
	site, err := s.Find(ctx, name)
	if err == nil && site.Dev == nil {
		return domain.Site{}, fmt.Errorf("%s is not a development site", name)
	}
	return site, err
}

func (s Sites) Find(ctx context.Context, name string) (domain.Site, error) {
	sites, err := s.List(ctx)
	if err != nil {
		return domain.Site{}, err
	}
	for _, site := range sites {
		if slices.Contains(siteNames(site), name) {
			return site, nil
		}
	}
	return domain.Site{}, fmt.Errorf("unknown site %q", name)
}

func (s Sites) Remove(ctx context.Context, name string) error {
	return updateField(ctx, s.Config, "sites", func(sites map[string]json.RawMessage) error {
		if sites[name] == nil {
			return fmt.Errorf("unknown site %q", name)
		}
		delete(sites, name)
		return nil
	})
}

func (s Sites) Import(ctx context.Context) ([]domain.ServiceResult, error) {
	found, err := s.Importer.Sites(ctx)
	result := make([]domain.ServiceResult, 0, len(found))
	for _, site := range found {
		outcome := domain.Outcome{State: domain.OK}
		if addErr := s.Add(ctx, site); addErr != nil {
			outcome.State, outcome.Reason = domain.Failed, addErr.Error()
			err = errors.Join(err, fmt.Errorf("%s: %w", site.Domain, addErr))
		}
		result = append(result, domain.ServiceResult{Target: site.Domain, Outcome: outcome})
	}
	return result, err
}
