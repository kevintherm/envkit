package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kevintherm/envkit/core/domain"
)

type memConfig struct{ doc map[string]json.RawMessage }

func (m *memConfig) Load(context.Context) (map[string]json.RawMessage, error) {
	out := make(map[string]json.RawMessage, len(m.doc))
	for k, v := range m.doc {
		out[k] = v
	}
	return out, nil
}

func (m *memConfig) Update(_ context.Context, change func(map[string]json.RawMessage) error) error {
	if m.doc == nil {
		m.doc = map[string]json.RawMessage{}
	}
	return change(m.doc)
}

type memSecrets map[string]string

func (m memSecrets) Get(_ context.Context, key string) (string, error) {
	if v, ok := m[key]; ok {
		return v, nil
	}
	return "", errors.New("not found")
}

func (m memSecrets) Set(_ context.Context, key, value string) error { m[key] = value; return nil }

type fakeCloudflare struct {
	zones   []domain.Zone
	tunnels map[string]string
	records map[string][]domain.DNSRecord
	calls   []string
	ingress []domain.TunnelRoute
}

func (f *fakeCloudflare) Zones(context.Context, string) ([]domain.Zone, error) { return f.zones, nil }

func (f *fakeCloudflare) Tunnel(_ context.Context, _, _, name string) (string, string, error) {
	if id := f.tunnels[name]; id != "" {
		return id, "run-" + id, nil
	}
	return "", "", nil
}

func (f *fakeCloudflare) CreateTunnel(_ context.Context, _, _, name string) (string, string, error) {
	f.calls = append(f.calls, "create-tunnel "+name)
	return "new", "run-new", nil
}

func (f *fakeCloudflare) Records(_ context.Context, _, _, name string) ([]domain.DNSRecord, error) {
	return f.records[name], nil
}

func (f *fakeCloudflare) CreateCNAME(_ context.Context, _, zone, name, target string) error {
	f.calls = append(f.calls, fmt.Sprintf("create %s %s %s", zone, name, target))
	return nil
}

func (f *fakeCloudflare) UpdateCNAME(_ context.Context, _, zone, id, name, target string) error {
	f.calls = append(f.calls, fmt.Sprintf("update %s %s %s %s", zone, id, name, target))
	return nil
}

func (f *fakeCloudflare) PutIngress(_ context.Context, _, _, _ string, routes []domain.TunnelRoute) error {
	f.ingress = routes
	return nil
}
