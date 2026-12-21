package paths

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func (l Layout) Open(ctx context.Context, create bool) (*os.Root, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	root, err := canonical(l.Root)
	if err != nil {
		return nil, err
	}
	if err := validateStateRoot(root); err != nil {
		return nil, err
	}
	if create {
		if err := os.MkdirAll(root, 0700); err != nil {
			return nil, err
		}
	}
	return os.OpenRoot(root)
}

// Validate checks a proposed state root without creating or opening it.
func (l Layout) Validate() error {
	root, err := canonical(l.Root)
	if err != nil {
		return err
	}
	return validateStateRoot(root)
}

func validateStateRoot(root string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	protected := []string{
		FlyEnvRoot(),
		filepath.Join(home, "Library", "FlyEnv"),
		filepath.Join(home, ".config", "FlyEnv"),
		filepath.Join(home, "Library", "Application Support", "FlyEnv"),
		filepath.Join(home, "Applications", "FlyEnv.app"),
		"/Library/Application Support/FlyEnv",
		"/Applications/FlyEnv.app",
	}
	for _, path := range protected {
		target, err := canonical(path)
		if err != nil {
			return err
		}
		if contains(target, root) || contains(root, target) {
			return fmt.Errorf("devkit state %q overlaps FlyEnv path %q", root, target)
		}
	}
	for part := root; part != filepath.Dir(part); part = filepath.Dir(part) {
		if strings.EqualFold(filepath.Base(part), "FlyEnv.app") {
			return fmt.Errorf("devkit state cannot be inside FlyEnv.app")
		}
	}
	return nil
}

func contains(parent, child string) bool {
	if runtime.GOOS == "darwin" {
		parent, child = strings.ToLower(parent), strings.ToLower(child)
	}
	rel, err := filepath.Rel(parent, child)
	return err == nil && filepath.IsLocal(rel)
}

func canonical(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	// A dangling symlink must not be treated as an absent directory.
	if _, err := os.Lstat(abs); !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("cannot resolve %q", abs)
	}
	parent, err := canonical(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(abs)), nil
}
