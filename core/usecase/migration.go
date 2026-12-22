package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

type MigrationItem struct {
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// MigrateFlyEnv previews or copies configuration. Database copying is a
// separate operation, because it requires compatible versions and shutdown.
func (s Services) MigrateFlyEnv(ctx context.Context, sites Sites, source domain.FlyEnvWorkspace, apply bool) ([]MigrationItem, error) {
	rows := make([]MigrationItem, 0)
	var combined error
	record := func(kind, name, detail string, issue error, write func() error) bool {
		row := MigrationItem{Kind: kind, Name: name, Status: "ready", Detail: detail}
		if issue != nil {
			row.Status, row.Detail = "review", issue.Error()
		} else if apply && write != nil {
			if err := write(); err != nil {
				row.Status, row.Detail = "failed", err.Error()
				combined = errors.Join(combined, fmt.Errorf("import %s %s: %w", kind, name, err))
			} else {
				row.Status = "imported"
			}
		}
		rows = append(rows, row)
		return row.Status == "ready" || row.Status == "imported"
	}
	if sites.Importer != nil {
		found, err := sites.Importer.Sites(ctx)
		if err != nil {
			record("site", "FlyEnv", "", err, nil)
		}
		configured, err := sites.List(ctx)
		if err != nil {
			return rows, err
		}
		names := map[string]bool{}
		for _, site := range configured {
			for _, name := range siteNames(site) {
				names[name] = true
			}
		}
		for _, site := range found {
			var issue error
			for _, name := range siteNames(site) {
				if names[name] {
					issue = fmt.Errorf("hostname %s is already assigned", name)
					break
				}
			}
			if record("site", site.Domain, site.WebServer(), issue, func() error { return sites.Add(ctx, site) }) {
				for _, name := range siteNames(site) {
					names[name] = true
				}
			}
		}
	}
	projects, err := s.Projects(ctx)
	if err != nil {
		return rows, err
	}
	projectIDs, projectNames := map[string]domain.Project{}, map[string]domain.Project{}
	for _, project := range projects {
		projectNames[project.Name] = project
	}
	for _, old := range source.Projects {
		project, err := s.translateProject(old)
		key := flyEnvModule(old.Module) + ":" + old.ID
		if existing, ok := projectNames[project.Name]; err == nil && ok {
			if reflect.DeepEqual(existing, project) {
				projectIDs[key] = existing
				rows = append(rows, MigrationItem{Kind: "project", Name: project.Name, Status: "existing", Detail: project.Directory})
				continue
			}
			err = fmt.Errorf("project %s is already registered with different settings", project.Name)
		}
		if record("project", project.Name, project.Directory, err, func() error { return s.AddProject(ctx, project, false) }) {
			projectIDs[key] = project
			projectNames[project.Name] = project
		}
	}
	groups, err := s.Groups(ctx)
	if err != nil {
		return rows, err
	}
	groupNames := map[string]bool{}
	for _, group := range groups {
		groupNames[group.Name] = true
	}
	for _, old := range source.Groups {
		group, err := s.translateGroup(old, projectIDs)
		if err == nil && groupNames[group.Name] {
			err = fmt.Errorf("group %s is already registered", group.Name)
		}
		var members []string
		for _, id := range group.Instances {
			members = append(members, string(id))
		}
		if record("group", group.Name, strings.Join(members, ", "), err, func() error { return s.addImportedGroup(ctx, group) }) {
			groupNames[group.Name] = true
		}
	}
	if s.FlyEnv != nil {
		databases, err := s.FlyEnvDataSources(ctx)
		if err != nil {
			record("database", "FlyEnv", "", err, nil)
		}
		for _, database := range databases {
			rows = append(rows, MigrationItem{Kind: "database", Name: database.Module, Status: "separate", Detail: "use envkit data import-flyenv after reviewing eligibility"})
		}
	}
	return rows, combined
}

func (s Services) translateGroup(old domain.FlyEnvGroup, projects map[string]domain.Project) (domain.Group, error) {
	group := domain.Group{Name: flyEnvName(old.Name), Instances: []domain.InstanceID{}, ContinueOnFailure: old.ContinueOnFailure}
	if !domain.InstanceID(group.Name).Valid() {
		return group, fmt.Errorf("invalid startup group name %q", old.Name)
	}
	for _, item := range old.Items {
		module := flyEnvModule(item.Module)
		var target string
		switch item.Type {
		case "service-version":
			m, err := s.Registry.Lookup(module)
			if err != nil || m.Service == nil {
				return group, fmt.Errorf("%s has no supported service lifecycle", item.Module)
			}
			version := groupVersion(item)
			if version == "" {
				return group, fmt.Errorf("cannot infer the pinned version for %s", module)
			}
			target = module + "@" + string(version)
		case "language-project":
			p, ok := projects[module+":"+item.ProjectID]
			if !ok || len(p.Ports) == 0 {
				return group, fmt.Errorf("%s project %s needs a runnable profile with a port", module, item.ProjectID)
			}
			target = domain.ProjectTarget + p.Name
		default:
			return group, fmt.Errorf("unsupported startup group member %q", item.Type)
		}
		group.Instances = append(group.Instances, domain.InstanceID(target))
	}
	return group, nil
}

func (s Services) addImportedGroup(ctx context.Context, group domain.Group) error {
	return updateField(ctx, s.Config, "groups", func(groups map[string]json.RawMessage) error {
		if groups[group.Name] != nil {
			return fmt.Errorf("group %q already exists", group.Name)
		}
		data, err := json.Marshal(group)
		if err == nil {
			groups[group.Name] = data
		}
		return err
	})
}
