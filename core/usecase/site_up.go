package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func (s Sites) validateSiteServices(targets []string) error {
	seen := make(map[string]bool)
	for _, target := range targets {
		name, version, pinned := strings.Cut(target, "@")
		module, err := s.Registry.Lookup(name)
		if err != nil {
			return fmt.Errorf("site dependency %q: %w", target, err)
		}
		if module.Service == nil || module.Service.TLSPort != 0 || name == "php" {
			return fmt.Errorf("%q cannot be used as a site dependency; select PHP and the web server on the site", target)
		}
		if seen[name] {
			return fmt.Errorf("duplicate site dependency %q", name)
		}
		seen[name] = true
		if pinned {
			if _, err := domain.ParseVersion(version); err != nil {
				return fmt.Errorf("site dependency %q: %w", target, err)
			}
		}
	}
	return nil
}

func (s Sites) Up(ctx context.Context, services Services, name string) ([]domain.ServiceResult, error) {
	site, err := s.Find(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := s.validateSite(site); err != nil {
		return nil, err
	}
	targets := append([]string(nil), site.Services...)
	if site.PHP != "" {
		targets = append(targets, "php@"+string(site.PHP))
	}
	rows, err := services.runBatch(ctx, "start", targets, 0, true, true)
	if err != nil {
		return append(rows, domain.ServiceResult{Target: site.WebServer(),
			Outcome: domain.Outcome{State: domain.Skipped, Reason: "a site dependency failed"}}), err
	}
	web, err := services.runBatch(ctx, "apply", []string{site.WebServer()}, 0, false, false)
	return append(rows, web...), err
}
