package nginx

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/core/domain"
)

func Service() *boundary.Service {
	return &boundary.Service{Binary: "nginx", DefaultPort: 8080, TLSPort: 8443, Stop: domain.Quit, Plan: Plan}
}

func Plan(in domain.ServiceInput) (domain.ServicePlan, error) {
	p := in.Paths
	config := filepath.Join(p.Server, "nginx.conf")
	temp := filepath.Join(p.Server, "tmp")
	pid := p.PID
	if pid == "" {
		pid = filepath.Join(p.Run, "nginx-native.pid")
	}
	socket := p.Socket
	if socket == "" {
		socket = filepath.Join(p.Run, "nginx.sock")
	}
	plan := domain.ServicePlan{
		Process: domain.ProcessSpec{ID: in.ID, Bin: in.Install.Bins["nginx"], Marker: config,
			Args: []string{"-p", p.Server, "-e", "stderr", "-c", config}},
		Stop:        domain.Quit,
		Port:        domain.PortSpec{Network: "tcp4", Host: "127.0.0.1", Port: in.Port},
		Dirs:        []string{p.Server, p.WWW, temp},
		NativeFiles: []string{pid},
		Socket:      socket,
	}
	plan.ReloadCheck = &domain.Command{Bin: plan.Process.Bin, Args: append([]string{"-t"}, plan.Process.Args...)}
	paths := []string{p.Server, p.WWW, temp, pid, socket}
	for _, path := range paths {
		if strings.ContainsAny(path, "$\r\n\x00") {
			return domain.ServicePlan{}, fmt.Errorf("unsupported nginx path %q", path)
		}
	}
	sites, tls, err := vhosts(in.Sites, in.Port, in.TLSPort)
	if err != nil {
		return domain.ServicePlan{}, err
	}
	if tls {
		plan.ExtraPorts = []domain.PortSpec{{Network: "tcp4", Host: "127.0.0.1", Port: in.TLSPort}}
	}
	q := strconv.Quote
	data := fmt.Sprintf(`%sdaemon off;
worker_processes 1;
pid %s;
error_log stderr notice;
events { worker_connections 256; }
http {
%s%s    access_log off;
    client_body_temp_path %s;
    proxy_temp_path %s;
    fastcgi_temp_path %s;
    uwsgi_temp_path %s;
    scgi_temp_path %s;
    server {
        listen %s;
        location = /ready { return 200; }
        location = /ready/$ENVKIT_CONFIG { return 200; }
        location / { return 404; }
    }
    server {
        listen 127.0.0.1:%d;
        server_name localhost;
        root %s;
        index index.html;
        location ~ /\. { return 404; }
        location ~ \.php(?:/|$) { return 404; }
        location / { try_files $uri $uri/ =404; }
    }
%s}
`, domain.ManagedHeader, q(pid), mimeTypes, upgradeMap, q(filepath.Join(temp, "client")), q(filepath.Join(temp, "proxy")),
		q(filepath.Join(temp, "fastcgi")), q(filepath.Join(temp, "uwsgi")), q(filepath.Join(temp, "scgi")), q("unix:"+socket),
		in.Port, q(p.WWW), sites)
	generation := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	plan.ReadyPath = "/ready/" + generation
	plan.Files = []domain.ManagedFile{{Path: config, Data: []byte(strings.Replace(data, "$ENVKIT_CONFIG", generation, 1))}}
	return plan, nil
}
