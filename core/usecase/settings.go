package usecase

import (
	"encoding/json"
	"fmt"
)

type settings struct {
	Version      string
	Root         string
	HostsAddress string
	Ports        map[string]uint16
}

func serviceSettings(raw json.RawMessage, name string) (settings, error) {
	var modules map[string]json.RawMessage
	var result settings
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &modules); err != nil {
			return result, fmt.Errorf("decode modules config: %w", err)
		}
		if entry := modules[name]; entry != nil {
			if err := json.Unmarshal(entry, &result); err != nil {
				return result, fmt.Errorf("decode %s config: %w", name, err)
			}
		}
	}
	return result, nil
}
