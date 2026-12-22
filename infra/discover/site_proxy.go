package discover

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func flyEnvProxyRules(text string) ([]domain.ProxyRule, error) {
	blocks := regexp.MustCompile(`(?s)#PWS-REVERSE-PROXY-BEGIN#(.*?)#PWS-REVERSE-PROXY-END#`)
	entry := regexp.MustCompile(`(?m)^\s*location\s+\^~\s+(\S+)\s*\{\s*proxy_pass\s+([^;\s]+);`)
	directive := regexp.MustCompile(`(?m)^\s*proxy_pass\s+`)
	var rules []domain.ProxyRule
	seen := map[string]string{}
	for _, block := range blocks.FindAllStringSubmatch(text, -1) {
		matches := entry.FindAllStringSubmatch(block[1], -1)
		if len(matches) != len(directive.FindAllStringIndex(block[1], -1)) {
			return nil, fmt.Errorf("FlyEnv proxy block contains directives that need manual review")
		}
		for _, match := range matches {
			rule := domain.ProxyRule{Path: domain.NormalizeBackendPath(match[1]), Upstream: match[2]}
			if rule.Path == "/" {
				rule.Upstream = strings.TrimSuffix(rule.Upstream, "/")
			}
			if err := rule.Validate(); err != nil {
				return nil, fmt.Errorf("FlyEnv proxy rule for %s: %w", rule.Path, err)
			}
			if previous, ok := seen[rule.Path]; ok {
				if previous != rule.Upstream {
					return nil, fmt.Errorf("FlyEnv proxy paths conflict at %s", rule.Path)
				}
				continue
			}
			seen[rule.Path] = rule.Upstream
			rules = append(rules, rule)
		}
	}
	if directive.MatchString(blocks.ReplaceAllString(text, "")) {
		return nil, fmt.Errorf("custom nginx proxy directives need manual review")
	}
	return rules, nil
}
