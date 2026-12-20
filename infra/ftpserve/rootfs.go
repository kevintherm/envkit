package ftpserve

import (
	"os"
	"path"
	"strings"
	"time"

	"github.com/spf13/afero"
)

// rootFS confines an FTP session to one directory. os.Root refuses paths
// and symlinks that resolve outside it, unlike afero.BasePathFs.
type rootFS struct{ root *os.Root }

// rel maps an FTP path ("/a/b", "a/../b") to a name inside the root.
func rel(name string) string {
	clean := strings.TrimPrefix(path.Clean("/"+name), "/")
	if clean == "" {
		return "."
	}
	return clean
}

func (f rootFS) Name() string { return "devkit-root" }

func (f rootFS) Create(name string) (afero.File, error) {
	return f.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
}

func (f rootFS) Open(name string) (afero.File, error) { return f.OpenFile(name, os.O_RDONLY, 0) }

func (f rootFS) OpenFile(name string, flag int, perm os.FileMode) (afero.File, error) {
	file, err := f.root.OpenFile(rel(name), flag, perm)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (f rootFS) Mkdir(name string, perm os.FileMode) error { return f.root.Mkdir(rel(name), perm) }

func (f rootFS) MkdirAll(name string, perm os.FileMode) error {
	return f.root.MkdirAll(rel(name), perm)
}

func (f rootFS) Remove(name string) error { return f.root.Remove(rel(name)) }

func (f rootFS) RemoveAll(name string) error {
	if rel(name) == "." {
		return os.ErrPermission
	}
	return f.root.RemoveAll(rel(name))
}

func (f rootFS) Rename(from, to string) error { return f.root.Rename(rel(from), rel(to)) }

func (f rootFS) Stat(name string) (os.FileInfo, error) { return f.root.Stat(rel(name)) }

func (f rootFS) Chmod(name string, mode os.FileMode) error { return f.root.Chmod(rel(name), mode) }

// Chown is refused: FTP users never change file ownership.
func (f rootFS) Chown(string, int, int) error { return os.ErrPermission }

func (f rootFS) Chtimes(name string, atime, mtime time.Time) error {
	return f.root.Chtimes(rel(name), atime, mtime)
}
