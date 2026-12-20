package cloudflare

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/url"
	"strconv"

	"github.com/kevintherm/devkit/core/domain"
)

func (c Client) Zones(ctx context.Context, token string) ([]domain.Zone, error) {
	var all []domain.Zone
	for page := 1; ; page++ {
		var zones []domain.Zone
		env, err := c.do(ctx, token, http.MethodGet, "/zones",
			url.Values{"per_page": {"50"}, "page": {strconv.Itoa(page)}}, nil, &zones)
		if err != nil {
			return nil, err
		}
		all = append(all, zones...)
		if page >= env.ResultInfo.TotalPages || page >= 100 {
			return all, nil
		}
	}
}

func (c Client) Tunnel(ctx context.Context, token, account, name string) (string, string, error) {
	var tunnels []struct{ ID, Name string }
	_, err := c.do(ctx, token, http.MethodGet, "/accounts/"+seg(account)+"/cfd_tunnel",
		url.Values{"name": {name}, "is_deleted": {"false"}}, nil, &tunnels)
	if err != nil || len(tunnels) == 0 {
		return "", "", err
	}
	id := tunnels[0].ID
	var run string
	_, err = c.do(ctx, token, http.MethodGet, "/accounts/"+seg(account)+"/cfd_tunnel/"+seg(id)+"/token", nil, nil, &run)
	return id, run, err
}

func (c Client) CreateTunnel(ctx context.Context, token, account, name string) (string, string, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", "", err
	}
	var created struct{ ID, Token string }
	_, err := c.do(ctx, token, http.MethodPost, "/accounts/"+seg(account)+"/cfd_tunnel", nil, map[string]string{
		"name": name, "tunnel_secret": base64.StdEncoding.EncodeToString(secret), "config_src": "cloudflare",
	}, &created)
	return created.ID, created.Token, err
}

func (c Client) Records(ctx context.Context, token, zoneID, name string) ([]domain.DNSRecord, error) {
	var records []domain.DNSRecord
	_, err := c.do(ctx, token, http.MethodGet, "/zones/"+seg(zoneID)+"/dns_records", url.Values{"name": {name}}, nil, &records)
	return records, err
}

func (c Client) CreateCNAME(ctx context.Context, token, zoneID, name, target string) error {
	_, err := c.do(ctx, token, http.MethodPost, "/zones/"+seg(zoneID)+"/dns_records", nil, cname(name, target), nil)
	return err
}

func (c Client) UpdateCNAME(ctx context.Context, token, zoneID, recordID, name, target string) error {
	_, err := c.do(ctx, token, http.MethodPut, "/zones/"+seg(zoneID)+"/dns_records/"+seg(recordID), nil, cname(name, target), nil)
	return err
}

func cname(name, target string) map[string]any {
	return map[string]any{"type": "CNAME", "name": name, "content": target, "proxied": true}
}

// PutIngress replaces the tunnel's remote ingress. Cloudflare requires a
// final catch-all rule, which is appended here.
func (c Client) PutIngress(ctx context.Context, token, account, tunnelID string, routes []domain.TunnelRoute) error {
	rules := make([]map[string]any, 0, len(routes)+1)
	for _, r := range routes {
		rule := map[string]any{"hostname": r.Hostname, "service": r.Service}
		if r.HostHeader != "" {
			rule["originRequest"] = map[string]string{"httpHostHeader": r.HostHeader}
		}
		rules = append(rules, rule)
	}
	rules = append(rules, map[string]any{"service": "http_status:404"})
	_, err := c.do(ctx, token, http.MethodPut, "/accounts/"+seg(account)+"/cfd_tunnel/"+seg(tunnelID)+"/configurations",
		nil, map[string]any{"config": map[string]any{"ingress": rules}}, nil)
	return err
}
