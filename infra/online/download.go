package online

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
)

const maxDownload = 4 << 30

func (i Installer) stageAsset(ctx context.Context, stage, files *os.Root, index int, asset asset) error {
	resp, err := i.get(ctx, asset.url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.ContentLength > maxDownload {
		return fmt.Errorf("download exceeds size limit")
	}
	name := "download-" + strconv.Itoa(index)
	file, err := stage.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer stage.Remove(name)
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return err
	}
	if size > maxDownload {
		return fmt.Errorf("download exceeds size limit")
	}
	if !bytes.Equal(hash.Sum(nil), asset.digest) {
		return fmt.Errorf("SHA-256 mismatch for %s", path.Base(asset.url.Path))
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if asset.subdir != "" {
		if err := files.Mkdir(asset.subdir, 0755); err != nil {
			return err
		}
		files, err = files.OpenRoot(asset.subdir)
		if err != nil {
			return err
		}
		defer files.Close()
	}
	return errors.Join(unpack(ctx, files, file, size, asset), ctx.Err())
}
