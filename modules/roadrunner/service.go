package roadrunner

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "rr", DefaultPort: 8091, RootConfig: true, ProjectConfig: true, Stop: domain.Terminate, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	profile, err := parseProject(in.Project)
	if err != nil {
		return domain.ServicePlan{}, err
	}
	config := filepath.Join(in.Paths.Server, "rr.yaml")
	temp := filepath.Join(in.Paths.Server, "tmp")
	addr := fmt.Sprintf("127.0.0.1:%d", in.Port)
	settings := map[string]any{"version": "3"}
	if profile.static {
		settings["fileserver"] = map[string]any{"address": addr, "serve": []map[string]string{{"prefix": "/", "root": "public"}}}
	} else {
		settings["server"] = map[string]string{"command": profile.command, "relay": "pipes"}
		settings["http"] = map[string]any{"address": addr, "pool": map[string]int{"num_workers": 1}}
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return domain.ServicePlan{}, err
	}
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["rr"], Marker: config,
			Args: []string{"serve", "-c", config, "-w", in.Root}, Env: map[string]string{"TMPDIR": temp}},
		Stop: domain.Terminate, Port: domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs: []string{temp}, Files: []domain.ManagedFile{{Path: config, Data: append([]byte(domain.ManagedHeader), data...)}},
	}, nil
}
