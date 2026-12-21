package boundary

import (
	"context"

	"github.com/kevintherm/envkit/core/domain"
)

// CloudflareAPI is the HTTP mechanism only. Naming, zone matching and record
// overwrite policy belong to the tunnel use case.
type CloudflareAPI interface {
	Zones(ctx context.Context, token string) ([]domain.Zone, error)
	// Tunnel returns the ID and run token of the named tunnel, or empty
	// strings when no live tunnel has that name.
	Tunnel(ctx context.Context, token, account, name string) (id, runToken string, err error)
	CreateTunnel(ctx context.Context, token, account, name string) (id, runToken string, err error)
	Records(ctx context.Context, token, zoneID, name string) ([]domain.DNSRecord, error)
	CreateCNAME(ctx context.Context, token, zoneID, name, target string) error
	UpdateCNAME(ctx context.Context, token, zoneID, recordID, name, target string) error
	PutIngress(ctx context.Context, token, account, tunnelID string, routes []domain.TunnelRoute) error
}

type SecretStore interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
}
