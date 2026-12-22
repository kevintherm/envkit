package usecase

import (
	"context"
	"fmt"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func (s Services) LogInstance(ctx context.Context, target string) (domain.InstanceID, error) {
	if name, ok := strings.CutPrefix(target, domain.ProjectTarget); ok {
		p, err := s.Project(ctx, name)
		return p.Instance(), err
	}
	name, version, explicit := strings.Cut(target, "@")
	m, err := s.Registry.Lookup(name)
	if err != nil {
		return "", err
	}
	if m.Service == nil {
		return "", fmt.Errorf("%s has no service log", name)
	}
	if !m.Service.MultiVersion {
		return domain.InstanceID(name), nil
	}
	if !explicit {
		doc, err := s.Config.Load(ctx)
		if err != nil {
			return "", err
		}
		settings, err := serviceSettings(doc["modules"], name)
		if err != nil {
			return "", err
		}
		version = settings.Version
		if version == "" {
			install, err := s.selectInstall(ctx, m, "")
			if err != nil {
				return "", err
			}
			version = string(install.Version)
		}
	}
	v, err := domain.ParseVersion(version)
	if err != nil {
		return "", err
	}
	return domain.InstanceID(name + "-" + v.MajorMinor()), nil
}
