package online

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/kevintherm/devkit/core/domain"
)

const nodeDist = "https://nodejs.org/dist/"

func (c Catalog) nodeVersions(ctx context.Context) ([]domain.Release, error) {
	if (runtime.GOOS != "darwin" && runtime.GOOS != "linux") || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		return nil, fmt.Errorf("Node.js catalog does not support %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	target := c.NodeIndex
	if target == "" {
		target = nodeDist + "index.json"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch Node.js releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Node.js catalog returned HTTP %d", resp.StatusCode)
	}
	var rows []struct {
		Version string
		Files   []string
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rows); err != nil {
		return nil, fmt.Errorf("decode Node.js catalog: %w", err)
	}
	arch := strings.ReplaceAll(runtime.GOARCH, "amd64", "x64")
	platform := runtime.GOOS + "-" + arch
	asset := platform
	if runtime.GOOS == "darwin" {
		asset = "osx-" + arch + "-tar"
	}
	releases := make([]domain.Release, 0)
	for _, row := range rows {
		version, err := domain.ParseVersion(row.Version)
		if err != nil || !slices.Contains(row.Files, asset) {
			continue
		}
		dir := "v" + string(version)
		url := fmt.Sprintf("%s%s/node-%s-%s.tar.gz", nodeDist, dir, dir, platform)
		releases = append(releases, domain.Release{Version: version, URL: url})
	}
	slices.SortStableFunc(releases, func(a, b domain.Release) int { return b.Version.Compare(a.Version) })
	return releases, nil
}
