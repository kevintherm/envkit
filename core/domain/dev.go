package domain

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

type DevProject struct {
	Frontend      string `json:"frontend"`
	Backend       string `json:"backend"`
	Package       string `json:"go_package"`
	FrontendPort  uint16 `json:"frontend_port"`
	BackendPort   uint16 `json:"backend_port"`
	RedirectHTTPS bool   `json:"redirect_https,omitempty"`
	// BackendPaths are the URL path prefixes nginx sends to Go. Empty means DefaultBackendPath.
	BackendPaths []string `json:"backend_paths,omitempty"`
}

const DefaultBackendPath = "/api"

const maxBackendPaths = 16

func (p DevProject) Validate() error {
	for _, dir := range []string{p.Frontend, p.Backend} {
		if !filepath.IsAbs(dir) || strings.ContainsAny(dir, "\r\n\x00") {
			return fmt.Errorf("invalid development directory %q", dir)
		}
	}
	if p.Package == "" || strings.HasPrefix(p.Package, "-") || strings.ContainsAny(p.Package, "\r\n\x00") {
		return fmt.Errorf("invalid Go main package %q", p.Package)
	}
	if p.FrontendPort < 1024 || p.BackendPort < 1024 || p.FrontendPort == p.BackendPort {
		return fmt.Errorf("frontend and backend require distinct ports between 1024 and 65535")
	}
	if len(p.BackendPaths) > maxBackendPaths {
		return fmt.Errorf("at most %d backend paths", maxBackendPaths)
	}
	for i, prefix := range p.BackendPaths {
		if err := validBackendPath(prefix); err != nil {
			return err
		}
		if slices.Contains(p.BackendPaths[:i], prefix) {
			return fmt.Errorf("backend path %s is listed twice", prefix)
		}
	}
	return nil
}

// Routes returns the path prefixes that go to the Go backend.
func (p DevProject) Routes() []string {
	if len(p.BackendPaths) == 0 {
		return []string{DefaultBackendPath}
	}
	return p.BackendPaths
}

// NormalizeBackendPath turns "storage/" into "/storage" so flags are forgiving.
func NormalizeBackendPath(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix != "" && !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	if len(prefix) > 1 {
		prefix = strings.TrimRight(prefix, "/")
	}
	return prefix
}

func validBackendPath(prefix string) error {
	ok := len(prefix) > 1 && len(prefix) <= 128 && prefix[0] == '/' && path.Clean(prefix) == prefix
	for _, r := range prefix {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("/-_.~", r)) {
			ok = false
		}
	}
	if !ok {
		return fmt.Errorf("invalid backend path %q: use a URL path such as /storage (letters, digits, - _ . ~)", prefix)
	}
	return nil
}

func (p DevProject) Ports() []uint16 {
	return []uint16{p.FrontendPort, p.BackendPort}
}
