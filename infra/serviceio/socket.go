package serviceio

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"syscall"
	"time"
)

func (f Files) prepareSocket(ctx context.Context, root *os.Root, path string) error {
	name, err := f.relative(path)
	if err != nil {
		return err
	}
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("unsafe service socket path %s", path)
	}
	dialer := net.Dialer{Timeout: time.Second}
	conn, err := dialer.DialContext(ctx, "unix", path)
	if err == nil {
		conn.Close()
		return fmt.Errorf("socket %s is already accepting connections", path)
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}
	return root.Remove(name)
}
