package inventory

import (
	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/modules/ftpsrv"
	"github.com/kevintherm/devkit/modules/mailpit"
	"github.com/kevintherm/devkit/modules/minio"
	"github.com/kevintherm/devkit/modules/pureftpd"
	"github.com/kevintherm/devkit/modules/rustfs"
)

// storage lists the P5 mail, FTP and object storage modules. FlyEnv installs
// Mailpit as app/static-mailpit-<v>, MinIO as app/minio-<v> and RustFS as
// app/rustfs/<v>.
func storage(executable string) []boundary.Module {
	return []boundary.Module{
		{Name: "mailpit", Service: mailpit.Service(), Kind: "service", Phase: 5, Formula: "mailpit", Catalog: "mailpit",
			Prefixes: []string{"static-mailpit"}, Bins: map[string][]string{"mailpit": {"bin/mailpit", "mailpit"}}},
		{Name: "pure-ftpd", Service: pureftpd.Service(), Kind: "service", Phase: 5, Formula: "pure-ftpd", InstallNeeds: []string{"pure-pw"},
			Bins: map[string][]string{"pure-ftpd": {"sbin/pure-ftpd", "pure-ftpd"}, "pure-pw": {"bin/pure-pw", "pure-pw"}}},
		{Name: "ftp-srv", Service: ftpsrv.Service(), Kind: "service", Phase: 5, Builtin: executable},
		{Name: "minio", Service: minio.Service(), Kind: "service", Phase: 5, Formula: "minio", Catalog: "minio",
			Bins: map[string][]string{"minio": {"bin/minio", "minio"}}},
		{Name: "rustfs", Service: rustfs.Service(), Kind: "service", Phase: 5, NestedApps: true, Catalog: "rustfs",
			Bins: map[string][]string{"rustfs": {"bin/rustfs", "rustfs"}}},
	}
}
