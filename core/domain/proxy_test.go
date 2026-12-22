package domain

import "testing"

func TestProxyRuleAcceptsOnlyLiteralOrigins(t *testing.T) {
	for _, origin := range []string{"http://localhost", "http://127.0.0.1:8000", "http://worker.test:8000"} {
		if err := (ProxyRule{Path: "/api", Upstream: origin}).Validate(); err != nil {
			t.Errorf("%s: %v", origin, err)
		}
	}
	for _, origin := range []string{"http://localhost:0", "http://a.test:65536", "http://localhost/api", "http://$host", "http://user@localhost", "https://localhost", "http://a.test;\ninclude"} {
		if err := (ProxyRule{Path: "/api", Upstream: origin}).Validate(); err == nil {
			t.Errorf("accepted unsupported origin %q", origin)
		}
	}
}
