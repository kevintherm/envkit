package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func (s Services) ConfigValue(ctx context.Context, key string) (json.RawMessage, error) {
	name, field, err := configKey(key)
	if err != nil {
		return nil, err
	}
	module, err := s.Registry.Lookup(name)
	if err != nil {
		return nil, err
	}
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := serviceSettings(doc["modules"], name)
	if err != nil {
		return nil, err
	}
	if field == "version" {
		return json.Marshal(settings.Version)
	}
	if field == "hosts-address" {
		if module.Service == nil || module.Service.TLSPort == 0 {
			return nil, fmt.Errorf("%s does not support virtual hosts", name)
		}
		address, err := settings.hostsAddress()
		if err != nil {
			return nil, err
		}
		return json.Marshal(address)
	}
	if field == "root" {
		if module.Service == nil || !module.Service.RootConfig {
			return nil, fmt.Errorf("%s has no root setting", name)
		}
		return json.Marshal(settings.Root)
	}
	fallback, ok := defaultPort(module, field)
	if !ok {
		return nil, fmt.Errorf("%s has no %s setting", name, field)
	}
	if port := settings.Ports[strings.TrimPrefix(field, "ports.")]; port != 0 {
		return json.Marshal(port)
	}
	return json.Marshal(fallback)
}

func (s Services) SetConfig(ctx context.Context, key, value string) error {
	name, field, err := configKey(key)
	if err != nil {
		return err
	}
	module, err := s.Registry.Lookup(name)
	if err != nil {
		return err
	}
	var port uint64
	var version domain.Version
	if field == "version" {
		if (module.Service == nil && module.Runtime == "") || module.Builtin != "" {
			return fmt.Errorf("%s has no version selector", name)
		}
		version, err = domain.ParseVersion(value)
		if err != nil {
			return err
		}
		binary := module.Runtime
		if binary == "" {
			binary = module.Service.Binary
		}
		_, err = s.installWithBinary(ctx, module, binary, version)
		if err != nil {
			return err
		}
	} else if field == "root" {
		if module.Service == nil || !module.Service.RootConfig || !filepath.IsAbs(value) {
			return fmt.Errorf("%s requires an absolute document root for a compatible service", key)
		}
		value = filepath.Clean(value)
	} else if field == "hosts-address" {
		if module.Service == nil || module.Service.TLSPort == 0 {
			return fmt.Errorf("%s does not support virtual hosts", name)
		}
		if !domain.LoopbackIPv4(value) {
			return fmt.Errorf("%s requires an IPv4 loopback address", key)
		}
	} else {
		if _, ok := defaultPort(module, field); !ok {
			return fmt.Errorf("%s has no %s setting", name, field)
		}
		port, err = strconv.ParseUint(value, 10, 16)
		if err != nil || port < 1024 {
			return fmt.Errorf("%s requires an unprivileged port from 1024 to 65535", key)
		}
	}
	return updateField(ctx, s.Config, "modules", func(modules map[string]json.RawMessage) error {
		entry, err := decodeField[json.RawMessage](modules[name])
		if err != nil {
			return err
		}
		if field == "version" {
			entry["version"], err = json.Marshal(version)
		} else if field == "root" {
			entry["root"], err = json.Marshal(value)
		} else if field == "hosts-address" {
			entry["hostsAddress"], err = json.Marshal(value)
		} else {
			ports, err := decodeField[json.RawMessage](entry["ports"])
			if err != nil {
				return err
			}
			ports[strings.TrimPrefix(field, "ports.")], err = json.Marshal(port)
			if err != nil {
				return err
			}
			entry["ports"], err = json.Marshal(ports)
			if err != nil {
				return err
			}
		}
		if err == nil {
			modules[name], err = json.Marshal(entry)
		}
		return err
	})
}

func configKey(key string) (string, string, error) {
	name, field, _ := strings.Cut(key, ".")
	if field == "version" || field == "root" || field == "hosts-address" || (strings.HasPrefix(field, "ports.") && len(field) > len("ports.")) {
		return name, field, nil
	}
	return "", "", fmt.Errorf("unsupported service setting %q", key)
}

// defaultPort reports whether the module has the named port and its default.
func defaultPort(module boundary.Module, field string) (uint16, bool) {
	service := module.Service
	if service == nil {
		return 0, false
	}
	switch name := strings.TrimPrefix(field, "ports."); name {
	case "main":
		return service.DefaultPort, service.DefaultPort != 0
	case "tls":
		return service.TLSPort, service.TLSPort != 0
	default:
		port, ok := service.Ports[name]
		return port, ok
	}
}
