package serviceio

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/kevintherm/envkit/infra/paths"
)

func (f Files) ProjectConfig(ctx context.Context, project string) ([]byte, error) {
	if !filepath.IsAbs(project) {
		return nil, fmt.Errorf("set roadrunner.root to an absolute project directory")
	}
	root, err := (paths.Layout{Root: project}).Open(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("open RoadRunner project: %w", err)
	}
	defer root.Close()
	info, err := root.Stat(paths.RoadRunnerProjectFile)
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("expected a regular %s in %s", paths.RoadRunnerProjectFile, project)
	}
	file, err := root.Open(paths.RoadRunnerProjectFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	const limit = 64 << 10
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, fmt.Errorf("RoadRunner project config exceeds %d bytes", limit)
	}
	return data, nil
}
