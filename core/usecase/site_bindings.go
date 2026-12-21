package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func (s Services) bindSites(ctx context.Context, server string, doc map[string]json.RawMessage) ([]domain.SiteBinding, error) {
	sites, err := sitesFrom(doc["sites"])
	if err != nil {
		return nil, err
	}
	var mkcert string
	bindings := make([]domain.SiteBinding, 0, len(sites))
	for _, site := range sites {
		if site.WebServer() != server {
			continue
		}
		binding := domain.SiteBinding{Site: site}
		if site.PHP != "" {
			id := domain.InstanceID("php-" + strings.TrimSpace(string(site.PHP)))
			binding.Socket = s.Files.Paths(id, site.PHP.MajorMinor()).Socket
		}
		if site.TLS && site.CA == domain.CAMkcert {
			if mkcert == "" {
				if mkcert, err = s.mkcertBinary(ctx, doc); err != nil {
					return nil, fmt.Errorf("site %s uses mkcert: %w", site.Domain, err)
				}
			}
			binding.PEM, err = s.Mkcert.Issue(ctx, mkcert, site)
		} else if site.TLS {
			binding.PEM, err = s.CA.Issue(ctx, site)
		}
		if err != nil {
			return nil, fmt.Errorf("issue site certificate for %s: %w", site.Domain, err)
		}
		bindings = append(bindings, binding)
	}
	return bindings, nil
}

// MkcertRoot reports the CAROOT of the selected mkcert, so the user can see
// which root a browser must trust.
func (s Services) MkcertRoot(ctx context.Context) (string, error) {
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return "", err
	}
	bin, err := s.mkcertBinary(ctx, doc)
	if err != nil {
		return "", err
	}
	return s.Mkcert.Root(ctx, bin)
}

func (s Services) mkcertBinary(ctx context.Context, doc map[string]json.RawMessage) (string, error) {
	if s.Mkcert == nil {
		return "", fmt.Errorf("the mkcert adapter is not configured")
	}
	module, err := s.Registry.Lookup(domain.CAMkcert)
	if err != nil {
		return "", err
	}
	settings, err := serviceSettings(doc["modules"], module.Name)
	if err != nil {
		return "", err
	}
	var version domain.Version
	if settings.Version != "" {
		if version, err = domain.ParseVersion(settings.Version); err != nil {
			return "", err
		}
	}
	install, err := s.installWithBinary(ctx, module, module.Runtime, version)
	if err != nil {
		return "", err
	}
	return install.Bins[module.Runtime], nil
}
