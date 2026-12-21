package online

import (
	"archive/tar"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

const maxUnpacked = 12 << 30
const maxEntries = 100_000

type archiveLink struct{ name, target string }

func unpack(ctx context.Context, root *os.Root, file *os.File, size int64, asset asset) error {
	name := strings.ToLower(path.Base(asset.url.Path))
	switch {
	case strings.HasSuffix(name, ".zip"):
		return unpackZip(ctx, root, file, size)
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"):
		reader, err := gzip.NewReader(file)
		if err != nil {
			return err
		}
		defer reader.Close()
		return unpackTar(ctx, root, reader)
	case strings.HasSuffix(name, ".tar.bz2"), strings.HasSuffix(name, ".tbz2"):
		return unpackTar(ctx, root, bzip2.NewReader(file))
	case strings.HasSuffix(name, ".tar.xz"):
		return unpackXZ(ctx, root, file)
	case strings.HasSuffix(name, ".tar"):
		return unpackTar(ctx, root, file)
	case asset.binary != "" && !strings.HasSuffix(name, ".gz"):
		return writeArchiveFile(root, asset.binary, 0755, file)
	case asset.binary != "":
		reader, err := gzip.NewReader(file)
		if err != nil {
			return err
		}
		defer reader.Close()
		stream := &io.LimitedReader{R: reader, N: maxUnpacked + 1}
		err = writeArchiveFile(root, asset.binary, 0755, stream)
		if stream.N == 0 {
			return fmt.Errorf("expanded download exceeds size limit")
		}
		return err
	default:
		return fmt.Errorf("unsupported package format: %s", name)
	}
}

func unpackXZ(ctx context.Context, root *os.Root, file *os.File) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, "xz", "--memlimit-decompress=256MiB", "-dc")
	cmd.Stdin = file
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("decompress .tar.xz (requires xz on PATH): %w", err)
	}
	err = unpackTar(ctx, root, out)
	if err != nil {
		cancel()
	}
	return errors.Join(err, cmd.Wait())
}

func unpackTar(ctx context.Context, root *os.Root, reader io.Reader) error {
	stream := &io.LimitedReader{R: reader, N: maxUnpacked + 1}
	t := tar.NewReader(stream)
	var links []archiveLink
	for count := 0; ; count++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		h, err := t.Next()
		if err == io.EOF {
			if _, err := io.Copy(io.Discard, stream); err != nil {
				return err
			}
			if stream.N == 0 {
				return fmt.Errorf("expanded archive exceeds size limit")
			}
			return createArchiveLinks(root, links)
		}
		if err != nil {
			return err
		}
		if count >= maxEntries {
			return fmt.Errorf("archive has too many entries")
		}
		name, err := archivePath(h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			err = root.MkdirAll(name, 0755)
		case tar.TypeReg:
			err = writeArchiveFile(root, name, h.FileInfo().Mode(), t)
		case tar.TypeSymlink:
			links = append(links, archiveLink{name, h.Linkname})
		default:
			return fmt.Errorf("unsupported tar entry %q", name)
		}
		if err != nil {
			return err
		}
	}
}

func archivePath(name string) (string, error) {
	if name == "" || strings.Contains(name, "\\") || !filepath.IsLocal(name) {
		return "", fmt.Errorf("unsafe path in archive: %q", name)
	}
	return filepath.Clean(name), nil
}

func writeArchiveFile(root *os.Root, name string, mode fs.FileMode, reader io.Reader) error {
	if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644|mode.Perm()&0111)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, reader)
	return errors.Join(err, file.Close())
}

func createArchiveLinks(root *os.Root, links []archiveLink) error {
	for _, link := range links {
		if err := checkLinkTarget(link.name, link.target); err != nil {
			return err
		}
		if err := root.MkdirAll(filepath.Dir(link.name), 0755); err != nil {
			return err
		}
		if err := root.Symlink(link.target, link.name); err != nil {
			return err
		}
	}
	return nil
}

func checkLinkTarget(name, target string) error {
	if target == "" || filepath.IsAbs(target) || strings.Contains(target, "\\") ||
		!filepath.IsLocal(filepath.Join(filepath.Dir(name), target)) {
		return fmt.Errorf("unsafe archive symlink %q", name)
	}
	return nil
}
