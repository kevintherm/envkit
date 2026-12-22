package serviceio

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/state"
)

type configUpdate struct {
	name string
	old  []byte
	next []byte
}

// UpdateConfig leaves the running service's sockets and PID files in place.
// The caller holds the instance lock through validation and activation.
func (f Files) UpdateConfig(ctx context.Context, plan domain.ServicePlan, activate func(bool) error) error {
	root, err := f.Layout.Open(ctx, false)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := f.checkNativeFiles(root, plan.NativeFiles); err != nil {
		return err
	}
	var updates []configUpdate
	for _, file := range plan.Files {
		update, err := f.configUpdate(root, file)
		if err != nil {
			return err
		}
		if update.old == nil || !bytes.Equal(update.old, update.next) {
			updates = append(updates, update)
		}
	}
	var written []configUpdate
	for _, update := range updates {
		if err := state.Replace(ctx, root, update.name, update.next); err != nil {
			return restoreConfig(ctx, root, written, err)
		}
		written = append(written, update)
	}
	if plan.ReloadCheck != nil {
		if err := f.commands(ctx, []domain.Command{*plan.ReloadCheck}); err != nil {
			return restoreConfig(ctx, root, written, err)
		}
	}
	if err := activate(len(updates) > 0); err != nil {
		return restoreConfig(ctx, root, written, err)
	}
	return nil
}

func (f Files) configUpdate(root *os.Root, file domain.ManagedFile) (configUpdate, error) {
	if _, err := f.directory(root, filepath.Dir(file.Path)); err != nil {
		return configUpdate{}, err
	}
	name, err := f.relative(file.Path)
	if err != nil {
		return configUpdate{}, err
	}
	existing, err := readManagedConfig(root, name, file.Path)
	return configUpdate{name: name, old: existing, next: file.Data}, err
}

func restoreConfig(ctx context.Context, root *os.Root, updates []configUpdate, cause error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	for _, update := range updates {
		var err error
		if update.old == nil {
			err = root.Remove(update.name)
		} else {
			err = state.Replace(ctx, root, update.name, update.old)
		}
		if err != nil {
			cause = errors.Join(cause, fmt.Errorf("restore %s: %w", update.name, err))
		}
	}
	return cause
}
