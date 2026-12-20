package php

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "php-fpm", MultiVersion: true, Stop: domain.Quit, Plan: plan}
}

func plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	cfg := filepath.Join(p.Server, "php-fpm.conf")
	for _, path := range []string{p.Socket, p.PID, p.WWW, p.Server} {
		if strings.ContainsAny(path, "\"\\\r\n\x00$") {
			return domain.ServicePlan{}, fmt.Errorf("unsupported PHP-FPM path %q", path)
		}
	}
	data := fmt.Sprintf(`%s[global]
pid = %s
error_log = /dev/stderr
daemonize = no
[www]
listen = %s
listen.mode = 0600
pm = ondemand
pm.max_children = 4
chdir = %s
php_admin_value[session.save_path] = %s
php_admin_value[upload_tmp_dir] = %s
`, domain.ManagedINIHeader, strconv.Quote(p.PID), strconv.Quote(p.Socket), strconv.Quote(p.WWW),
		strconv.Quote(p.Server), strconv.Quote(p.Server))
	return domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["php-fpm"], Marker: cfg,
			Args: []string{"-n", "-F", "-p", p.Server, "-y", cfg}},
		Stop: domain.Quit, Socket: p.Socket,
		Dirs: []string{p.Server, p.WWW}, NativeFiles: []string{p.PID},
		Files: []domain.ManagedFile{{Path: cfg, Data: []byte(data)}},
	}, nil
}
