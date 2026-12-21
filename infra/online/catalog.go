package online

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime"
	"slices"
	"time"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

type Catalog struct {
	Endpoint  string
	NodeIndex string
}

const endpoint = "https://api.one-env.com/api/version/fetch"

func (c Catalog) Versions(ctx context.Context, m boundary.Module) ([]domain.Release, error) {
	if m.Catalog == "node" {
		return c.nodeVersions(ctx)
	}
	if m.Catalog == "" {
		return nil, fmt.Errorf("%s has no online catalog", m.Name)
	}
	osName, arch, err := platform()
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{"app": m.Catalog, "os": osName, "arch": arch})
	if err != nil {
		return nil, err
	}
	target := c.Endpoint
	if target == "" {
		target = endpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s releases: %w", m.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s catalog returned HTTP %d", m.Name, resp.StatusCode)
	}
	var result struct {
		Code int
		Data []struct{ Version, URL string }
	}
	decoder := json.NewDecoder(io.LimitReader(resp.Body, 4<<20))
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("decode %s catalog: %w", m.Name, err)
	}
	if result.Code != 200 {
		return nil, fmt.Errorf("%s catalog returned code %d", m.Name, result.Code)
	}
	releases := make([]domain.Release, 0, len(result.Data))
	for _, row := range result.Data {
		version, err := domain.ParseVersion(row.Version)
		link, urlErr := url.Parse(row.URL)
		if err != nil || urlErr != nil || link.Scheme != "https" || link.Hostname() == "" || link.User != nil {
			continue
		}
		releases = append(releases, domain.Release{Version: version, URL: row.URL})
	}
	if len(result.Data) > 0 && len(releases) == 0 {
		return nil, fmt.Errorf("%s catalog returned no valid release entries", m.Name)
	}
	slices.SortStableFunc(releases, func(a, b domain.Release) int { return b.Version.Compare(a.Version) })
	return releases, nil
}

func platform() (string, string, error) {
	osName := runtime.GOOS
	if osName == "darwin" {
		osName = "mac"
	}
	switch runtime.GOARCH {
	case "arm64":
		return osName, "arm", nil
	case "amd64":
		return osName, "x86", nil
	default:
		return "", "", fmt.Errorf("catalog does not support %s/%s", runtime.GOOS, runtime.GOARCH)
	}
}
