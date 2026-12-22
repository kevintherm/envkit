package serviceio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
	"github.com/kevintherm/envkit/infra/state"
)

type Files struct{ Layout paths.Layout }

func (f Files) Paths(id domain.InstanceID, dataKey string) domain.ServicePaths {
	name := string(id)
	return domain.ServicePaths{
		Server: f.Layout.Server(name), Run: f.Layout.Run(), WWW: f.Layout.DefaultWWW(),
		Data:   filepath.Join(f.Layout.Data(name), dataKey),
		Socket: f.Layout.Socket(name), PID: f.Layout.NativePID(name),
	}
}

func (f Files) WithLock(ctx context.Context, id domain.InstanceID, action func() error) error {
	if !id.Valid() {
		return fmt.Errorf("invalid service instance %q", id)
	}
	root, err := f.Layout.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := f.directory(root, f.Layout.Run()); err != nil {
		return err
	}
	name, err := f.relative(f.Layout.ServiceLock(string(id)))
	if err != nil {
		return err
	}
	lock, err := state.Lock(ctx, root, name)
	if err != nil {
		return err
	}
	defer lock.Close()
	return action()
}

func (f Files) Prepare(ctx context.Context, plan domain.ServicePlan) error {
	root, err := f.Layout.Open(ctx, true)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, dir := range append(append([]string{}, plan.Dirs...), f.Layout.Run()) {
		if _, err := f.directory(root, dir); err != nil {
			return err
		}
	}
	if err := f.checkNativeFiles(root, plan.NativeFiles); err != nil {
		return err
	}
	if plan.Socket != "" {
		if err := f.prepareSocket(ctx, root, plan.Socket); err != nil {
			return err
		}
	}
	for _, file := range plan.Files {
		if err := f.writeManaged(ctx, root, file); err != nil {
			return err
		}
	}
	if plan.Init != nil {
		if err := f.initialize(ctx, root, *plan.Init); err != nil {
			return err
		}
	}
	return f.commands(ctx, plan.Commands)
}

func (f Files) checkNativeFiles(root *os.Root, paths []string) error {
	for _, path := range paths {
		name, err := f.relative(path)
		if err != nil {
			return err
		}
		info, err := root.Lstat(name)
		if err == nil && (!info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1) {
			return fmt.Errorf("unsafe service state file %s", path)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (f Files) writeManaged(ctx context.Context, root *os.Root, file domain.ManagedFile) error {
	if _, err := f.directory(root, filepath.Dir(file.Path)); err != nil {
		return err
	}
	name, err := f.relative(file.Path)
	if err != nil {
		return err
	}
	existing, err := readManagedConfig(root, name, file.Path)
	if err != nil {
		return err
	}
	if existing != nil && bytes.Equal(existing, file.Data) {
		return nil
	}
	return state.Replace(ctx, root, name, file.Data)
}

func readManagedConfig(root *os.Root, name, path string) ([]byte, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("unsafe service config %s", path)
	}
	data, err := root.ReadFile(name)
	if err == nil && !bytes.HasPrefix(data, []byte(domain.ManagedHeader)) && !bytes.HasPrefix(data, []byte(domain.ManagedINIHeader)) {
		err = fmt.Errorf("service config %s lacks the managed header", path)
	}
	return data, err
}

func (f Files) relative(abs string) (string, error) {
	name, err := filepath.Rel(f.Layout.Root, abs)
	if err != nil || !filepath.IsLocal(name) {
		return "", fmt.Errorf("service path outside envkit state: %q", abs)
	}
	return name, nil
}

func (f Files) directory(root *os.Root, path string) (string, error) {
	name, err := f.relative(path)
	if err != nil {
		return "", err
	}
	current := "."
	for part := range strings.SplitSeq(name, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := root.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			err = root.Mkdir(current, 0700)
			if err == nil {
				continue
			}
			if errors.Is(err, fs.ErrExist) {
				info, err = root.Lstat(current)
			}
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("unsafe service state directory %q", current)
		}
	}
	return name, nil
}
