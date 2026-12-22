// Package inventory supplies discovery metadata for the CLI foundation.
package inventory

import (
	"slices"

	"github.com/kevintherm/envkit/core/boundary"
	"github.com/kevintherm/envkit/modules/apache"
	"github.com/kevintherm/envkit/modules/caddy"
	"github.com/kevintherm/envkit/modules/frankenphp"
	"github.com/kevintherm/envkit/modules/httpserve"
	"github.com/kevintherm/envkit/modules/mysql"
	"github.com/kevintherm/envkit/modules/nginx"
	"github.com/kevintherm/envkit/modules/php"
	"github.com/kevintherm/envkit/modules/postgresql"
	"github.com/kevintherm/envkit/modules/redis"
)

func Registry(executable string) boundary.Registry {
	return boundary.NewRegistry(append([]boundary.Module{
		{Name: "nginx", Service: nginx.Service(), Kind: "service", Phase: 1, Formula: "nginx", Catalog: "nginx",
			Bins: map[string][]string{"nginx": {"bin/nginx", "sbin/nginx", "nginx"}}},
		{Name: "php", Runtime: "php", Service: php.Service(), Kind: "runtime/service", Phase: 1, Formula: "php", Catalog: "php",
			Prefixes: []string{"static-php"},
			Bins:     map[string][]string{"php": {"bin/php", "php"}, "php-fpm": {"sbin/php-fpm", "bin/php-fpm", "php-fpm"}}},
		{Name: "mysql", Service: mysql.Service(), Kind: "service", Phase: 1, Formula: "mysql", Catalog: "mysql",
			Bins: map[string][]string{"mysqld": {"bin/mysqld", "libexec/bin/mysqld"}}},
		{Name: "postgresql", Service: postgresql.Service(), Kind: "service", Phase: 1, Formula: "postgresql", BrewFormula: "postgresql@18", Catalog: "postgresql", InstallNeeds: []string{"initdb"},
			Bins: map[string][]string{"postgres": {"bin/postgres", "libexec/bin/postgres"}, "initdb": {"bin/initdb", "libexec/bin/initdb"}}},
		{Name: "redis", Service: redis.Service(), Kind: "service", Phase: 1, Formula: "redis", Catalog: "redis",
			Bins: map[string][]string{"redis-server": {"bin/redis-server", "redis-server"}}},
		{Name: "apache", Service: apache.Service(), Kind: "service", Phase: 2, Formula: "httpd", Catalog: "apache",
			Prefixes: []string{"httpd"}, Bins: map[string][]string{"httpd": {"bin/httpd", "sbin/httpd", "sbin/apache2", "httpd"}},
			LibraryDirs: []string{"lib/httpd/modules", "modules", "libexec/apache2", "lib/apache2/modules", "libexec", "lib64/httpd/modules"}},
		{Name: "caddy", Service: caddy.Service(), Kind: "service", Phase: 2, Formula: "caddy", Catalog: "caddy",
			Prefixes: []string{"static-caddy"}, Bins: map[string][]string{"caddy": {"bin/caddy", "caddy"}}},
		{Name: "frankenphp", NestedApps: true, Service: frankenphp.Service(), Kind: "service", Phase: 2, Formula: "frankenphp", Catalog: "frankenphp",
			Bins: map[string][]string{"frankenphp": {"bin/frankenphp", "frankenphp"}}},
		{Name: "http-serve", Service: httpserve.Service(), Kind: "service", Phase: 2, Builtin: executable},
	}, slices.Concat(runtimes(), network(executable), storage(executable), containers(), extended())...))
}
