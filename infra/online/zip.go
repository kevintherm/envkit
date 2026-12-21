package online

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

func unpackZip(ctx context.Context, root *os.Root, file *os.File, size int64) error {
	z, err := zip.NewReader(file, size)
	if err != nil {
		return err
	}
	if len(z.File) > maxEntries {
		return fmt.Errorf("archive has too many entries")
	}
	var links []archiveLink
	remaining := uint64(maxUnpacked)
	for _, entry := range z.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		name, err := archivePath(entry.Name)
		if err != nil {
			return err
		}
		if entry.UncompressedSize64 > remaining {
			return fmt.Errorf("expanded archive exceeds size limit")
		}
		remaining -= entry.UncompressedSize64
		mode := entry.Mode()
		if mode.IsDir() {
			if err := root.MkdirAll(name, 0755); err != nil {
				return err
			}
			continue
		}
		r, err := entry.Open()
		if err != nil {
			return err
		}
		switch {
		case mode.IsRegular():
			err = writeArchiveFile(root, name, mode, r)
		case mode.Type() == fs.ModeSymlink:
			var target []byte
			target, err = io.ReadAll(io.LimitReader(r, 4097))
			if err == nil && len(target) > 4096 {
				err = fmt.Errorf("archive symlink target too long")
			}
			links = append(links, archiveLink{name, string(target)})
		default:
			err = fmt.Errorf("unsupported zip entry %q", name)
		}
		if err := errors.Join(err, r.Close()); err != nil {
			return err
		}
	}
	return createArchiveLinks(root, links)
}
