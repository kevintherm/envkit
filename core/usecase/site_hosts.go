package usecase

import (
	"context"
	"fmt"

	"github.com/kevintherm/envkit/core/domain"
)

func (s Sites) HostEntries(ctx context.Context) ([]domain.HostEntry, error) {
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return nil, err
	}
	sites, err := sitesFrom(doc["sites"])
	if err != nil {
		return nil, err
	}
	var entries []domain.HostEntry
	for _, site := range sites {
		cfg, err := serviceSettings(doc["modules"], site.WebServer())
		if err != nil {
			return nil, err
		}
		address, err := cfg.hostsAddress()
		if err != nil {
			return nil, fmt.Errorf("%s hosts-address: %w", site.WebServer(), err)
		}
		for _, name := range siteNames(site) {
			entries = append(entries, domain.HostEntry{Name: name, Address: address})
		}
	}
	return entries, nil
}

func (s settings) hostsAddress() (string, error) {
	if s.HostsAddress == "" {
		return domain.DefaultHostsAddress, nil
	}
	if !domain.LoopbackIPv4(s.HostsAddress) {
		return "", fmt.Errorf("expected an IPv4 loopback address")
	}
	return s.HostsAddress, nil
}
