package domain

import (
	"fmt"
	"path/filepath"
	"strings"
)

func Hostname(name string) bool {
	if len(name) > 253 || name == "" {
		return false
	}
	for label := range strings.SplitSeq(name, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

func (s Site) Validate() error {
	for _, name := range append([]string{s.Domain}, s.Aliases...) {
		if !Hostname(name) {
			return fmt.Errorf("invalid site hostname %q", name)
		}
	}
	if s.Dev != nil {
		if !s.TLS {
			return fmt.Errorf("development sites require HTTPS")
		}
		if s.DocumentRoot != "" || s.PHP != "" || len(s.Proxy) > 0 {
			return fmt.Errorf("omit the document root, PHP version, and site proxy rules for a development site")
		}
		if err := s.Dev.Validate(); err != nil {
			return err
		}
	} else if !filepath.IsAbs(s.DocumentRoot) || strings.ContainsAny(s.DocumentRoot, "$\r\n\x00") {
		return fmt.Errorf("invalid site document root %q", s.DocumentRoot)
	}
	if len(s.Proxy) > 32 {
		return fmt.Errorf("at most 32 proxy rules are supported")
	}
	proxyPaths := map[string]bool{}
	for _, rule := range s.Proxy {
		if err := rule.Validate(); err != nil {
			return err
		}
		if proxyPaths[rule.Path] {
			return fmt.Errorf("duplicate proxy path %q", rule.Path)
		}
		proxyPaths[rule.Path] = true
	}
	if s.CA != "" && s.CA != CAEnvkit && s.CA != CAMkcert && s.CA != legacyCA {
		return fmt.Errorf("site certificate authority must be %q or %q", CAEnvkit, CAMkcert)
	}
	if s.CA != "" && !s.TLS {
		return fmt.Errorf("a certificate authority applies only to TLS sites")
	}
	if s.PHP != "" {
		version, err := ParseVersion(string(s.PHP))
		if err != nil || version.MajorMinor() != string(s.PHP) {
			return fmt.Errorf("PHP must be a major.minor version")
		}
	}
	return nil
}

const (
	CAEnvkit = "envkit"
	CAMkcert = "mkcert"
	legacyCA = "devkit"
)

type SiteBinding struct {
	Site
	Socket string
	PEM    string
}

func (s Site) WebServer() string {
	if s.Server == "" {
		return "nginx"
	}
	return s.Server
}
