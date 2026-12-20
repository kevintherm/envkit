package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// TunnelRoute publishes one public hostname through Cloudflare to a local origin.
type TunnelRoute struct {
	Hostname   string `json:"hostname"`
	Service    string `json:"service"`
	HostHeader string `json:"host_header,omitempty"`
}

func (r TunnelRoute) Validate() error {
	if !Hostname(r.Hostname) {
		return fmt.Errorf("invalid public hostname %q", r.Hostname)
	}
	if r.HostHeader != "" && !Hostname(r.HostHeader) {
		return fmt.Errorf("invalid host header %q", r.HostHeader)
	}
	if !loopbackOrigin(r.Service) {
		return fmt.Errorf("tunnel origin must be http(s)://<loopback>[:port] without a path, got %q", r.Service)
	}
	return nil
}

// loopbackOrigin accepts http(s)://host[:port][/] where host is localhost,
// 127.x.x.x or [::1]. core may not import net, so this parses by hand.
func loopbackOrigin(raw string) bool {
	rest, ok := strings.CutPrefix(raw, "http://")
	if !ok {
		if rest, ok = strings.CutPrefix(raw, "https://"); !ok {
			return false
		}
	}
	rest = strings.TrimSuffix(rest, "/")
	host, port := rest, ""
	if strings.HasPrefix(rest, "[::1]") {
		host, port = "[::1]", strings.TrimPrefix(rest, "[::1]")
	} else if i := strings.LastIndexByte(rest, ':'); i >= 0 {
		host, port = rest[:i], rest[i:]
	}
	if port != "" {
		n, err := strconv.Atoi(strings.TrimPrefix(port, ":"))
		if !strings.HasPrefix(port, ":") || err != nil || n < 1 || n > 65535 {
			return false
		}
	}
	if host == "localhost" || host == "[::1]" {
		return true
	}
	octets := strings.Split(host, ".")
	if len(octets) != 4 || octets[0] != "127" {
		return false
	}
	for _, o := range octets {
		if n, err := strconv.Atoi(o); err != nil || n < 0 || n > 255 || strconv.Itoa(n) != o {
			return false
		}
	}
	return true
}

// TunnelSettings is the top-level "tunnel" config entry. The API token is
// kept in the secret store, never in config.json.
type TunnelSettings struct {
	AccountID string        `json:"account_id,omitempty"`
	Routes    []TunnelRoute `json:"routes,omitempty"`
}

type Zone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DNSRecord struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
}

// TunnelSecretKey names the API token in the secret store.
const TunnelSecretKey = "cloudflare-api-token"
