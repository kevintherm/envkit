package httpserve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kevintherm/envkit/core/domain"
	"github.com/kevintherm/envkit/infra/paths"
)

func Run(ctx context.Context, layout paths.Layout, config string) error {
	state, err := layout.Open(ctx, false)
	if err != nil {
		return err
	}
	defer state.Close()
	name, err := filepath.Rel(layout.Root, config)
	if err != nil || !filepath.IsLocal(name) {
		return fmt.Errorf("static server config must be under ENVKIT_HOME")
	}
	data, err := state.ReadFile(name)
	if err != nil {
		return err
	}
	raw, ok := strings.CutPrefix(string(data), domain.ManagedHeader)
	if !ok {
		return fmt.Errorf("static server config is missing its managed header")
	}
	var settings domain.HTTPServeConfig
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return err
	}
	if settings.Port < 1024 || !filepath.IsAbs(settings.Root) {
		return fmt.Errorf("static server requires an absolute root and an unprivileged port")
	}
	root, err := os.OpenRoot(settings.Root)
	if err != nil {
		return fmt.Errorf("open static root: %w", err)
	}
	defer root.Close()

	files := http.FileServerFS(publicFS{root.FS()})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !strings.EqualFold(host, "localhost") && host != "127.0.0.1" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(int(settings.Port)))
	server := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	listen := net.ListenConfig{}
	listener, err := listen.Listen(ctx, "tcp4", addr)
	if err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		err := server.Shutdown(shutdown)
		if err != nil {
			_ = server.Close()
		}
		serveErr := <-done
		if errors.Is(serveErr, http.ErrServerClosed) {
			return err
		}
		return errors.Join(err, serveErr)
	}
}

type publicFS struct{ fs.FS }

func (f publicFS) Open(name string) (fs.File, error) {
	if name != "." {
		for part := range strings.SplitSeq(name, "/") {
			if !public(part) {
				return nil, fs.ErrNotExist
			}
		}
	}
	file, err := f.FS.Open(name)
	if dir, ok := file.(fs.ReadDirFile); ok {
		if info, statErr := file.Stat(); statErr == nil && info.IsDir() {
			return publicDir{dir}, err
		}
	}
	return file, err
}

type publicDir struct{ fs.ReadDirFile }

func (d publicDir) ReadDir(n int) ([]fs.DirEntry, error) {
	for {
		items, err := d.ReadDirFile.ReadDir(n)
		visible := items[:0]
		for _, item := range items {
			if public(item.Name()) {
				visible = append(visible, item)
			}
		}
		if n <= 0 || len(visible) != 0 || err != nil {
			return visible, err
		}
	}
}

func public(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".php", ".phtml", ".phar":
		return false
	}
	return !strings.HasPrefix(name, ".")
}
