package domain

import (
	"fmt"
	"path/filepath"
	"strings"
)

type DevProject struct {
	Frontend     string `json:"frontend"`
	Backend      string `json:"backend"`
	Package      string `json:"go_package"`
	FrontendPort uint16 `json:"frontend_port"`
	BackendPort  uint16 `json:"backend_port"`
}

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
	return nil
}

func (p DevProject) Ports() []uint16 {
	return []uint16{p.FrontendPort, p.BackendPort}
}
