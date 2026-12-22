package discover

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

func (s Scanner) Sites(ctx context.Context) ([]domain.Site, error) {
	dir := paths.FlyEnvVhosts(s.FlyEnv)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var sites []domain.Site
	var combined error
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return sites, errors.Join(combined, err)
		}
		if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".conf" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err == nil {
			var site domain.Site
			site, err = parseVhost(string(data))
			if err == nil {
				err = checkRewrite(string(data), paths.FlyEnvRewrites(s.FlyEnv), site)
			}
			if err == nil {
				sites = append(sites, site)
			}
		}
		if err != nil {
			combined = errors.Join(combined, fmt.Errorf("import %s: %w", entry.Name(), err))
		}
	}
	return sites, combined
}

func parseVhost(text string) (domain.Site, error) {
	var site domain.Site
	directives := regexp.MustCompile(`(?m)^\s*(server_name|root|listen|include)[ \t]+([^;\n]+);`)
	php := regexp.MustCompile(`(?:^|/)enable-php-([0-9]+)([0-9])\.conf$`)
	for _, match := range directives.FindAllStringSubmatch(text, -1) {
		value := strings.Trim(strings.TrimSpace(match[2]), "\"'")
		switch match[1] {
		case "server_name":
			if names := strings.Fields(strings.ToLower(value)); site.Domain == "" && len(names) != 0 {
				site.Domain, site.Aliases = names[0], names[1:]
			}
		case "root":
			if site.DocumentRoot == "" {
				site.DocumentRoot = value
			}
		case "listen":
			for _, field := range strings.Fields(value) {
				site.TLS = site.TLS || field == "ssl"
			}
		case "include":
			if version := php.FindStringSubmatch(value); len(version) > 0 {
				site.PHP = domain.Version(version[1] + "." + version[2])
			}
		}
	}
	var err error
	if site.Proxy, err = flyEnvProxyRules(text); err != nil {
		return site, err
	}
	return site, site.Validate()
}

func checkRewrite(text, dir string, site domain.Site) error {
	include := regexp.MustCompile(`(?m)^\s*include[ 	]+([^;
]+);`)
	for _, match := range include.FindAllStringSubmatch(text, -1) {
		path := strings.Trim(strings.TrimSpace(match[1]), "\"'")
		if !strings.Contains(path, "/vhost/rewrite/") {
			continue
		}
		if filepath.Clean(filepath.Dir(path)) != filepath.Clean(dir) || filepath.Ext(path) != ".conf" {
			return fmt.Errorf("rewrite include for %s is outside FlyEnv's rewrite directory", site.Domain)
		}
		info, err := os.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("invalid rewrite file for %s", site.Domain)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var lines []string
		for line := range strings.SplitSeq(string(data), "\n") {
			if trimmed := strings.TrimSpace(line); !strings.HasPrefix(trimmed, "#") {
				lines = append(lines, trimmed)
			}
		}
		rule := strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
		if rule == "" || (site.PHP != "" && rule == "location / { try_files $uri $uri/ /index.php?$query_string; }") {
			continue
		}
		return fmt.Errorf("%s has custom nginx rewrites that the importer cannot translate", site.Domain)
	}
	return nil
}
