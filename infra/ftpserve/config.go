package ftpserve

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/kevintherm/devkit/core/domain"
	"github.com/kevintherm/devkit/infra/paths"
)

// load reads the managed worker config, which must live under DEVKIT_HOME and
// keep its managed header.
func load(ctx context.Context, layout paths.Layout, config string) (domain.FTPServerConfig, error) {
	var cfg domain.FTPServerConfig
	state, err := layout.Open(ctx, false)
	if err != nil {
		return cfg, err
	}
	defer state.Close()
	name, err := filepath.Rel(layout.Root, config)
	if err != nil || !filepath.IsLocal(name) {
		return cfg, fmt.Errorf("ftp config must be under DEVKIT_HOME")
	}
	data, err := state.ReadFile(name)
	if err != nil {
		return cfg, err
	}
	raw, ok := strings.CutPrefix(string(data), domain.ManagedHeader)
	if !ok {
		return cfg, fmt.Errorf("ftp config is missing its managed header")
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return cfg, err
	}
	if cfg.Port < 1024 || cfg.PassiveStart < 1024 || cfg.PassiveEnd < cfg.PassiveStart {
		return cfg, fmt.Errorf("ftp worker requires unprivileged control and passive ports")
	}
	for _, account := range cfg.Accounts {
		if err := account.Validate(); err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}
