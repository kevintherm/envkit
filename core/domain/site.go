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
	if !filepath.IsAbs(s.DocumentRoot) || strings.ContainsAny(s.DocumentRoot, "$\r\n\x00") {
		return fmt.Errorf("invalid site document root %q", s.DocumentRoot)
	}
	if s.CA != "" && s.CA != CADevkit && s.CA != CAMkcert {
		return fmt.Errorf("site certificate authority must be %q or %q", CADevkit, CAMkcert)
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
	CADevkit = "devkit"
	CAMkcert = "mkcert"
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
