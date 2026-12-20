package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

// Tunnel owns Cloudflare Tunnel settings and provisions the remote side
// before the cloudflare-tunnel service starts.
type Tunnel struct {
	Config  boundary.ConfigRepo
	API     boundary.CloudflareAPI
	Secrets boundary.SecretStore
}

const tunnelField = "tunnel"

var accountID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (t Tunnel) Settings(ctx context.Context) (domain.TunnelSettings, error) {
	doc, err := t.Config.Load(ctx)
	if err != nil {
		return domain.TunnelSettings{}, err
	}
	var settings domain.TunnelSettings
	if raw := doc[tunnelField]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &settings); err != nil {
			return settings, fmt.Errorf("decode tunnel config: %w", err)
		}
	}
	return settings, nil
}

func (t Tunnel) update(ctx context.Context, change func(*domain.TunnelSettings) error) error {
	return t.Config.Update(ctx, func(doc map[string]json.RawMessage) error {
		var settings domain.TunnelSettings
		if raw := doc[tunnelField]; len(raw) != 0 {
			if err := json.Unmarshal(raw, &settings); err != nil {
				return fmt.Errorf("decode tunnel config: %w", err)
			}
		}
		if err := change(&settings); err != nil {
			return err
		}
		data, err := json.Marshal(settings)
		doc[tunnelField] = data
		return err
	})
}

func (t Tunnel) SetAccount(ctx context.Context, id string) error {
	id = strings.ToLower(strings.TrimSpace(id))
	if !accountID.MatchString(id) {
		return fmt.Errorf("a Cloudflare account ID is 32 hexadecimal characters")
	}
	return t.update(ctx, func(s *domain.TunnelSettings) error { s.AccountID = id; return nil })
}

func (t Tunnel) SetToken(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return fmt.Errorf("the API token must be a single non-empty line")
	}
	return t.Secrets.Set(ctx, domain.TunnelSecretKey, token)
}

func (t Tunnel) AddRoute(ctx context.Context, route domain.TunnelRoute) error {
	route.Hostname = strings.ToLower(route.Hostname)
	if err := route.Validate(); err != nil {
		return err
	}
	return t.update(ctx, func(s *domain.TunnelSettings) error {
		if slices.ContainsFunc(s.Routes, func(r domain.TunnelRoute) bool { return r.Hostname == route.Hostname }) {
			return fmt.Errorf("route %s already exists", route.Hostname)
		}
		s.Routes = append(s.Routes, route)
		return nil
	})
}

// RemoveRoute changes local config only. The DNS record stays in Cloudflare
// until the user deletes it, because it may be in use elsewhere.
func (t Tunnel) RemoveRoute(ctx context.Context, hostname string) error {
	return t.update(ctx, func(s *domain.TunnelSettings) error {
		before := len(s.Routes)
		s.Routes = slices.DeleteFunc(s.Routes, func(r domain.TunnelRoute) bool { return r.Hostname == strings.ToLower(hostname) })
		if len(s.Routes) == before {
			return fmt.Errorf("unknown route %q", hostname)
		}
		return nil
	})
}

func (t Tunnel) Zones(ctx context.Context) ([]domain.Zone, error) {
	token, err := t.token(ctx)
	if err != nil {
		return nil, err
	}
	return t.API.Zones(ctx, token)
}

func (t Tunnel) token(ctx context.Context) (string, error) {
	token, err := t.Secrets.Get(ctx, domain.TunnelSecretKey)
	if err != nil {
		return "", fmt.Errorf("read the Cloudflare API token (set it with `devkit tunnel token set`): %w", err)
	}
	return token, nil
}

// tunnelName is stable per API token, matching FlyEnv's scheme, so a restart
// reuses the same tunnel instead of creating another.
func tunnelName(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "devkit-tunnel-" + hex.EncodeToString(sum[:])[:12]
}

var errNoRoutes = errors.New("add a route first with `devkit tunnel route add`")
