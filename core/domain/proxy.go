package domain

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type ProxyRule struct {
	Path     string `json:"path"`
	Upstream string `json:"upstream"`
}

func (r ProxyRule) Validate() error {
	if r.Path != "/" {
		if err := validBackendPath(r.Path); err != nil {
			return err
		}
	}
	authority, ok := strings.CutPrefix(r.Upstream, "http://")
	host, port, sep := strings.Cut(authority, ":")
	if !ok || !Hostname(host) {
		return fmt.Errorf("proxy upstream must be a literal HTTP origin, for example http://127.0.0.1:3000")
	}
	if sep {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return fmt.Errorf("invalid proxy upstream port")
		}
	}
	return nil
}

// Routes lists longest matching segments first and includes the hidden Vite
// fallback for development sites.
func (s Site) Routes() []ProxyRule {
	routes := slices.Clone(s.Proxy)
	if s.Dev != nil {
		for _, path := range s.Dev.Routes() {
			routes = append(routes, ProxyRule{Path: path, Upstream: fmt.Sprintf("http://127.0.0.1:%d", s.Dev.BackendPort)})
		}
		routes = append(routes, ProxyRule{Path: "/", Upstream: fmt.Sprintf("http://127.0.0.1:%d", s.Dev.FrontendPort)})
	}
	slices.SortStableFunc(routes, func(a, b ProxyRule) int { return len(b.Path) - len(a.Path) })
	return routes
}

func (s Site) ProxiesAll() bool {
	return s.Dev != nil || slices.ContainsFunc(s.Proxy, func(rule ProxyRule) bool { return rule.Path == "/" })
}
