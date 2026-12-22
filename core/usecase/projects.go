package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func (s Services) Projects(ctx context.Context) ([]domain.Project, error) {
	doc, err := s.Config.Load(ctx)
	if err != nil {
		return nil, err
	}
	projects, err := decodeField[domain.Project](doc["projects"])
	if err != nil {
		return nil, fmt.Errorf("decode projects: %w", err)
	}
	rows := make([]domain.Project, 0, len(projects))
	for _, name := range slices.Sorted(maps.Keys(projects)) {
		rows = append(rows, projects[name])
	}
	return rows, nil
}

func (s Services) Project(ctx context.Context, name string) (domain.Project, error) {
	projects, err := s.Projects(ctx)
	if err != nil {
		return domain.Project{}, err
	}
	for _, project := range projects {
		if project.Name == name {
			return project, project.Validate()
		}
	}
	return domain.Project{}, fmt.Errorf("unknown project %q", name)
}

func (s Services) AddProject(ctx context.Context, project domain.Project, replace bool) error {
	if err := s.validateProject(project); err != nil {
		return err
	}
	return updateField(ctx, s.Config, "projects", func(projects map[string]json.RawMessage) error {
		if _, ok := projects[project.Name]; ok && !replace {
			return fmt.Errorf("project %q already exists", project.Name)
		}
		data, err := json.Marshal(project)
		if err == nil {
			projects[project.Name] = data
		}
		return err
	})
}

func (s Services) validateProject(project domain.Project) error {
	if err := project.Validate(); err != nil {
		return err
	}
	for name := range project.Runtimes {
		m, err := s.Registry.Lookup(name)
		if err != nil {
			return err
		}
		if m.Runtime == "" {
			return fmt.Errorf("%s is not a runtime", name)
		}
	}
	return nil
}

func (s Services) ProjectRuntimes(ctx context.Context, p domain.Project) ([]RuntimeEnvironment, error) {
	var env []RuntimeEnvironment
	for _, name := range slices.Sorted(maps.Keys(p.Runtimes)) {
		version, err := domain.ParseVersion(string(p.Runtimes[name]))
		if err != nil {
			return nil, err
		}
		runtime, err := s.runtimeEnvironment(ctx, name, version)
		if err != nil {
			return nil, err
		}
		env = append(env, runtime)
	}
	return env, nil
}

func (s Services) runProject(ctx context.Context, action, name string) (domain.InstanceID, error) {
	id := domain.Project{Name: name}.Instance()
	if !id.Valid() || !domain.InstanceID(name).Valid() {
		return "", fmt.Errorf("invalid project name %q", name)
	}
	return id, s.Files.WithLock(ctx, id, func() error {
		if action == "stop" || action == "restart" {
			if err := s.Processes.Stop(ctx, id, domain.Terminate); err != nil || action == "stop" {
				return err
			}
		}
		project, err := s.Project(ctx, name)
		if err != nil {
			return err
		}
		if _, err := s.ProjectRuntimes(ctx, project); err != nil {
			return err
		}
		if len(project.Ports) == 0 {
			return fmt.Errorf("starting a project in the background requires a readiness port")
		}
		paths := s.Files.Paths(id, "")
		spec := domain.ProcessSpec{ID: id, Bin: s.Executable, Marker: paths.Server, Args: []string{"project-worker", paths.Server, name}}
		plan := domain.ServicePlan{Process: spec, Stop: domain.Terminate, Dirs: []string{paths.Server}}
		for _, port := range project.Ports {
			plan.ExtraPorts = append(plan.ExtraPorts, domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: port})
		}
		plan.Port, plan.ExtraPorts = plan.ExtraPorts[0], plan.ExtraPorts[1:]
		return s.start(ctx, &boundary.Service{Plan: func(domain.ServiceInput) (domain.ServicePlan, error) {
			return plan, nil
		}}, domain.ServiceInput{ID: id})
	})
}
