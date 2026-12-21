package serviceio

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/state"
)

func (f Files) initialize(ctx context.Context, root *os.Root, spec domain.Initialization) error {
	data, err := f.relative(spec.Data)
	if err != nil {
		return err
	}
	marker := filepath.Join(data, initMarker)
	if info, err := root.Lstat(marker); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("invalid database initialization marker %s", marker)
		}
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	dir, err := root.Open(data)
	if err != nil {
		return err
	}
	entries, err := dir.ReadDir(-1)
	dir.Close()
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return fmt.Errorf("%s contains data without a successful envkit initialization marker", spec.Data)
	}
	log, err := f.relative(spec.Log)
	if err != nil {
		return err
	}
	file, err := root.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 || info.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("unsafe initialization log %s", spec.Log)
	}
	if spec.Password != "" {
		name, err := f.relative(spec.Password)
		if err != nil {
			return err
		}
		if err := state.Replace(ctx, root, name, []byte(rand.Text()+"\n")); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, spec.Bin, spec.Args...)
	cmd.Dir = filepath.Dir(spec.Log)
	cmd.Env = append(os.Environ(), "HOME="+cmd.Dir, "TMPDIR="+cmd.Dir)
	cmd.Stdout, cmd.Stderr = file, file
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("initialize database: %w (see %s)", err, spec.Log)
	}
	return state.Replace(context.WithoutCancel(ctx), root, marker, []byte("initialized\n"))
}
