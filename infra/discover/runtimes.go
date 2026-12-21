package discover

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

func scanRuntimeRoots(ctx context.Context, name string, add addInstall) error {
	if name == "go" {
		if err := add(paths.StandardGoRoot(), "", "system"); err != nil {
			return err
		}
	}
	for _, dir := range paths.RuntimeRoots(name) {
		err := entries(ctx, dir, func(entry os.DirEntry) error {
			return add(filepath.Join(dir, entry.Name()), entry.Name(), "system")
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func installedVersion(name, dir, fallback string) (domain.Version, error) {
	switch name {
	case "go":
		if fallback == "" {
			data, err := os.ReadFile(filepath.Join(dir, "VERSION"))
			if err == nil {
				line, _, _ := strings.Cut(string(data), "\n")
				return domain.ParseVersion(strings.TrimPrefix(strings.TrimSpace(line), "go"))
			}
		}
	case "java":
		for _, relative := range []string{"libexec/openjdk.jdk/Contents/Home/release", "Contents/Home/release", "release"} {
			if version := releaseValue(filepath.Join(dir, relative), "", "JAVA_VERSION"); version != "" {
				return domain.ParseVersion(version)
			}
		}
	case "rust":
		value := releaseValue(filepath.Join(dir, "lib", "rustlib", "multirust-channel-manifest.toml"), "[pkg.rustc]", "version")
		if first, _, _ := strings.Cut(value, " "); first != "" {
			return domain.ParseVersion(first)
		}
		fallback, _, _ = strings.Cut(fallback, "-aarch64-")
		fallback, _, _ = strings.Cut(fallback, "-x86_64-")
	}
	return domain.ParseVersion(fallback)
}

func releaseValue(path, section, field string) string {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	scanner := bufio.NewScanner(io.LimitReader(file, 2<<20))
	current := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") {
			current = line
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && current == section && strings.TrimSpace(key) == field {
			return strings.Trim(strings.TrimSpace(value), "\"")
		}
	}
	return ""
}
