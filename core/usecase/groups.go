package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

func (s Services) Groups(ctx context.Context) ([]domain.Group, error) {
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return nil, err
	}
	groups, err := decodeField[domain.Group](doc["groups"])
	if err != nil {
		return nil, err
	}
	result := make([]domain.Group, 0, len(groups))
	for _, name := range slices.Sorted(maps.Keys(groups)) {
		result = append(result, groups[name])
	}
	return result, nil
}

func (s Services) EditGroup(ctx context.Context, action, name string, targets []string) error {
	if !domain.InstanceID(name).Valid() {
		return fmt.Errorf("invalid group name %q", name)
	}
	for _, target := range targets {
		if project, ok := strings.CutPrefix(target, domain.ProjectTarget); ok {
			if _, err := s.Project(ctx, project); err != nil {
				return err
			}
			continue
		}
		module, rawVersion, hasVersion := strings.Cut(target, "@")
		m, err := s.Registry.Lookup(module)
		if err != nil {
			return err
		}
		if m.Service == nil {
			return fmt.Errorf("%s has no service lifecycle", target)
		}
		if hasVersion {
			if _, err := domain.ParseVersion(rawVersion); err != nil {
				return err
			}
		}
	}
	return updateField(ctx, s.Config, "groups", func(groups map[string]json.RawMessage) error {
		raw, exists := groups[name]
		switch action {
		case "rm":
			if !exists {
				return fmt.Errorf("unknown group %q", name)
			}
			delete(groups, name)
			return nil
		case "create":
			if exists {
				return fmt.Errorf("group %q already exists", name)
			}
		case "add":
			if !exists {
				return fmt.Errorf("unknown group %q", name)
			}
		default:
			return fmt.Errorf("unknown group action %q", action)
		}
		group, err := decodeField[json.RawMessage](raw)
		if err != nil {
			return err
		}
		var members []string
		if raw := group["instances"]; len(raw) > 0 {
			if err := json.Unmarshal(raw, &members); err != nil {
				return err
			}
		}
		if members == nil {
			members = []string{}
		}
		for _, target := range targets {
			if !slices.Contains(members, target) {
				members = append(members, target)
			}
		}
		var encodeErr error
		group["name"], encodeErr = json.Marshal(name)
		if encodeErr != nil {
			return encodeErr
		}
		group["instances"], encodeErr = json.Marshal(members)
		if encodeErr == nil {
			groups[name], encodeErr = json.Marshal(group)
		}
		return encodeErr
	})
}

func (s Services) RunGroup(ctx context.Context, action, name string) ([]domain.ServiceResult, error) {
	groups, err := s.Groups(ctx)
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		if group.Name == name {
			targets := make([]string, 0, len(group.Instances))
			for _, member := range group.Instances {
				targets = append(targets, string(member))
			}
			if action == "stop" {
				slices.Reverse(targets)
			}
			starting := action == "start"
			return s.runBatch(ctx, action, targets, 0, starting, starting && !group.ContinueOnFailure)
		}
	}
	return nil, fmt.Errorf("unknown group %q", name)
}
