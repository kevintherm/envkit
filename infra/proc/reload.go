package proc

import (
	"context"
	"fmt"
	"path/filepath"
	"syscall"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/state"
)

func (r Runner) Reload(ctx context.Context, id domain.InstanceID) error {
	dir, err := r.open(ctx, id, false)
	if err != nil {
		return err
	}
	defer dir.Close()
	name := filepath.Base(r.Paths.PidFile(string(id)))
	lock, err := state.Lock(ctx, dir, name+".lock")
	if err != nil {
		return err
	}
	defer lock.Close()
	rec, err := readRecord(dir, name)
	if err != nil {
		return err
	}
	running, err := r.signal(ctx, rec, syscall.SIGHUP)
	if err == nil && !running {
		err = fmt.Errorf("%s stopped before reload", id)
	}
	return err
}
