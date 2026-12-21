package online

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

type asset struct {
	url    *url.URL
	digest []byte
	subdir string
	binary string
}

func (i Installer) assets(ctx context.Context, m boundary.Module, r domain.Release, sums []string) ([]asset, error) {
	link, err := downloadURL(r.URL)
	if err != nil {
		return nil, err
	}
	items := []asset{{url: link}}
	if m.Name == "php" && link.Host == "dl.static-php.dev" && strings.Contains(path.Base(link.Path), "-fpm-") {
		cli := *link
		cli.Path = strings.Replace(link.Path, "-fpm-", "-cli-", 1)
		cli.RawPath = ""
		items[0].subdir = "sbin"
		items = append(items, asset{url: &cli, subdir: "bin"})
	}
	if len(sums) != 0 && len(sums) != len(items) {
		return nil, fmt.Errorf("%s requires %d SHA-256 values for this download", m.Name, len(items))
	}
	for index := range items {
		item := &items[index]
		bins := m.InstallBinaries()
		if len(bins) == 1 {
			item.binary = bins[0]
		}
		var sum string
		if len(sums) > 0 {
			sum = sums[index]
		} else {
			sum, err = i.publishedDigest(ctx, item.url)
			if err != nil {
				return nil, err
			}
		}
		item.digest, err = hex.DecodeString(sum)
		if err != nil || len(item.digest) != sha256.Size {
			return nil, fmt.Errorf("invalid SHA-256 for %s", path.Base(item.url.Path))
		}
	}
	return items, nil
}

func downloadURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || path.Base(u.Path) == "." || u.Path == "/" {
		return nil, fmt.Errorf("download needs an HTTPS URL with a filename and no credentials or fragment")
	}
	return u, nil
}

func (i Installer) get(ctx context.Context, link *url.URL) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link.String(), nil)
	if err != nil {
		return nil, err
	}
	client := http.Client{}
	if i.Client != nil {
		client = *i.Client
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if _, err := downloadURL(req.URL.String()); err != nil {
			return err
		}
		if len(via) >= 10 {
			return fmt.Errorf("too many redirects")
		}
		return nil
	}
	result, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s from %s: %w", path.Base(link.Path), link.Hostname(), err)
	}
	if result.StatusCode != http.StatusOK {
		result.Body.Close()
		return nil, fmt.Errorf("download %s from %s: HTTP %d", path.Base(link.Path), link.Hostname(), result.StatusCode)
	}
	return result, nil
}

func (i Installer) publishedDigest(ctx context.Context, link *url.URL) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	var sum string
	var err error
	switch link.Host {
	case "nodejs.org":
		sum, err = i.nodeDigest(ctx, link)
	case "github.com":
		sum, err = i.githubDigest(ctx, link)
	case "go.dev":
		sum, err = i.goDigest(ctx, link)
	}
	if err != nil {
		return "", fmt.Errorf("look up SHA-256 for %s: %w (or provide --sha256)", path.Base(link.Path), err)
	}
	if sum == "" {
		return "", fmt.Errorf("no published SHA-256 found for %s. Provide a trusted digest with --sha256", path.Base(link.Path))
	}
	return sum, nil
}

func (i Installer) nodeDigest(ctx context.Context, link *url.URL) (string, error) {
	if !strings.HasPrefix(link.Path, "/dist/v") {
		return "", nil
	}
	manifest := link.ResolveReference(&url.URL{Path: "SHASUMS256.txt"})
	resp, err := i.get(ctx, manifest)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	lines := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) == 2 && fields[1] == path.Base(link.Path) {
			return fields[0], nil
		}
	}
	return "", lines.Err()
}

func (i Installer) githubDigest(ctx context.Context, link *url.URL) (string, error) {
	parts := strings.Split(strings.Trim(link.Path, "/"), "/")
	if len(parts) != 6 || parts[2] != "releases" || parts[3] != "download" {
		return "", nil
	}
	endpoint, err := url.Parse(fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/tags/%s", url.PathEscape(parts[0]), url.PathEscape(parts[1]), url.PathEscape(parts[4])))
	if err != nil {
		return "", err
	}
	resp, err := i.get(ctx, endpoint)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	// Match the asset name within the repository and release from the download URL.
	var listing struct {
		Assets []struct{ Name, Digest string }
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&listing); err != nil {
		return "", err
	}
	for _, asset := range listing.Assets {
		if sum, ok := strings.CutPrefix(asset.Digest, "sha256:"); asset.Name == parts[5] && ok {
			return sum, nil
		}
	}
	return "", nil
}

func (i Installer) goDigest(ctx context.Context, link *url.URL) (string, error) {
	endpoint := &url.URL{Scheme: "https", Host: "go.dev", Path: "/dl/", RawQuery: "mode=json&include=all"}
	resp, err := i.get(ctx, endpoint)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var releases []struct {
		Files []struct{ Filename, SHA256 string }
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(&releases); err != nil {
		return "", err
	}
	for _, release := range releases {
		for _, file := range release.Files {
			if file.Filename == path.Base(link.Path) {
				return file.SHA256, nil
			}
		}
	}
	return "", nil
}
