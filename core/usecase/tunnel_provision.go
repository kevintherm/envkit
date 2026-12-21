package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

const tunnelSuffix = ".cfargotunnel.com"

// Provision implements boundary.Provisioner for the cloudflare-tunnel service.
// DNS changes that succeed are kept even when a later route fails, and the
// error names which routes completed.
func (t Tunnel) Provision(ctx context.Context, _ domain.ServiceInput) (map[string]string, error) {
	settings, err := t.Settings(ctx)
	if err != nil {
		return nil, err
	}
	if settings.AccountID == "" {
		return nil, fmt.Errorf("set the account with `envkit tunnel account <id>`")
	}
	if len(settings.Routes) == 0 {
		return nil, errNoRoutes
	}
	token, err := t.token(ctx)
	if err != nil {
		return nil, err
	}
	name := tunnelName(token)
	id, run, err := t.API.Tunnel(ctx, token, settings.AccountID, name)
	if err == nil && id == "" {
		id, run, err = t.API.CreateTunnel(ctx, token, settings.AccountID, name)
	}
	if err != nil {
		return nil, fmt.Errorf("tunnel %s: %w", name, err)
	}
	zones, err := t.API.Zones(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("list zones: %w", err)
	}
	var done []string
	var failed error
	for _, route := range settings.Routes {
		if err := t.route(ctx, token, zones, route, id+tunnelSuffix); err != nil {
			failed = errors.Join(failed, fmt.Errorf("%s: %w", route.Hostname, err))
			continue
		}
		done = append(done, route.Hostname)
	}
	if failed != nil {
		return nil, fmt.Errorf("DNS routes failed (completed: %s): %w", list(done), failed)
	}
	if err := t.API.PutIngress(ctx, token, settings.AccountID, id, settings.Routes); err != nil {
		return nil, fmt.Errorf("set ingress rules: %w", err)
	}
	return map[string]string{"TUNNEL_TOKEN": run}, nil
}

func (t Tunnel) route(ctx context.Context, token string, zones []domain.Zone, route domain.TunnelRoute, target string) error {
	zone, ok := zoneFor(zones, route.Hostname)
	if !ok {
		return fmt.Errorf("no zone in this account covers the hostname")
	}
	records, err := t.API.Records(ctx, token, zone.ID, route.Hostname)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return t.API.CreateCNAME(ctx, token, zone.ID, route.Hostname, target)
	}
	if len(records) > 1 || records[0].Type != "CNAME" || !strings.HasSuffix(records[0].Content, tunnelSuffix) {
		return fmt.Errorf("an existing %s record would be replaced; remove it first", records[0].Type)
	}
	if records[0].Content == target {
		return nil
	}
	return t.API.UpdateCNAME(ctx, token, zone.ID, records[0].ID, route.Hostname, target)
}

// zoneFor picks the most specific zone, so sub.example.com wins over example.com.
func zoneFor(zones []domain.Zone, hostname string) (domain.Zone, bool) {
	var best domain.Zone
	for _, zone := range zones {
		if (hostname == zone.Name || strings.HasSuffix(hostname, "."+zone.Name)) && len(zone.Name) > len(best.Name) {
			best = zone
		}
	}
	return best, best.ID != ""
}

func list(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}
