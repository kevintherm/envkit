package serviceio

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/domain"
)

func (f Files) FollowLog(ctx context.Context, id domain.InstanceID, lines int, out io.Writer) error {
	if !id.Valid() {
		return fmt.Errorf("invalid log instance %q", id)
	}
	root, err := f.Layout.Open(ctx, false)
	if err != nil {
		return err
	}
	defer root.Close()
	path, err := f.relative(f.Layout.LogFile(string(id)))
	if err != nil {
		return err
	}
	info, err := root.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("invalid service log %s", path)
	}
	file, err := root.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	const limit = 16 << 10
	start := max(info.Size()-limit, 0)
	if _, err := file.Seek(start, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(file, info.Size()-start))
	if err != nil {
		return err
	}
	chunks := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	if len(data) > 0 && lines > 0 {
		if _, err := fmt.Fprintln(out, strings.Join(chunks[max(0, len(chunks)-lines):], "\n")); err != nil {
			return err
		}
	}
	if _, err := file.Seek(info.Size(), io.SeekStart); err != nil {
		return err
	}
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	buf := make([]byte, 16<<10)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			n, err := file.Read(buf)
			if err != nil && err != io.EOF {
				return err
			}
			if n > 0 {
				if _, err := out.Write(buf[:n]); err != nil {
					return err
				}
			}
		}
	}
}
