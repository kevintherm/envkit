# FlyEnv on-disk layout (read-only to devkit)

Observed 2026-12-21 on this machine, cross-checked against `master:src/fork/module/*`.

## Directories under `~/Library/FlyEnv`

- `app/<name>-<version>/`: static builds that FlyEnv downloaded, for example `nginx-1.28.0/{sbin,conf,html,logs}`.
- `env/<module>`: a symlink to the selected Homebrew keg, for example `env/php -> /opt/homebrew/Cellar/php@8.3/8.3.36_1`. Discovery has to resolve these links and deduplicate the installs by real path.
- `server/<module>/`: generated configs, data and logs. Examples:
  - `server/mysql/my-26.10.cnf`, `server/mysql/data-26.10/` (data keyed by major.minor) and `server/mysql/mysql.pid` while it runs. On this machine the data is 9.4 GB, and `my-26.10.cnf` sets `sql-mode=NO_ENGINE_SUBSTITUTION`, which devkit's MySQL config doesn't. Apps that rely on non-strict SQL may behave differently.
  - `server/postgresql/postgresql<major>/`, with `postmaster.pid` inside while it runs (`master:src/fork/module/Postgresql/index.ts`)
  - `server/php/83/conf/php-fpm.conf`
  - `server/redis/redis-8.conf` and `start-8.10.3.sh` (a `nohup` launcher that echoes `##FlyEnv-Process-ID$!...##`)
  - `server/nginx/common/conf/enable-php-83.conf`, the PHP location block that vhosts include
- `server/CA/`: FlyEnv's root CA (`FlyEnv-Root-CA.{crt,key}`) and per-site certs in `CA/<id>/CA-<id>.{crt,key}`.

## Sites

- `server/host.json`, the site list, is **encrypted**. It's tied to FlyEnv's RSA key and license logic (`getRSAKey` in `master:src/fork/module/Host/index.ts`). Don't try to decrypt it.
- Import sites by parsing `server/vhost/nginx/*.conf` instead:
  - `server_name` gives the domain and its aliases
  - `root` gives the document root
  - `listen <n> ssl` means the site uses SSL
  - `include enable-php-XY.conf` gives the PHP major.minor
  - `include ".../vhost/rewrite/<id>.conf"` points to the rewrite rules. The [importer](../../infra/discover/sites.go) recognizes the PHP front-controller rule and reports unsupported custom rewrites.
  - the cert is re-issued from devkit's own CA, not copied
- Example on this machine: `insight.test` → `/Users/kevin/Work/Insight/sight_backend/Nixon/public`, with PHP 8.3, SSL and a Laravel-style rewrite.

## Ports, sockets and markers that devkit must avoid

- nginx vhosts listen on `78` and `443`, running as root through the helper.
- mysql: port `3306`, socket `/tmp/mysql.sock`, with `bind-address = 127.0.0.1`.
- PHP-FPM: `/tmp/phpwebstudy-php-cgi-<XY>.sock`.
- The hosts block is delimited by `#X-HOSTS-BEGIN#` … `#X-HOSTS-END#` (`master:src/fork/module/Host/SystemHostsBlock.ts`).

## Binary discovery details

- 2026-12-21, `master:src/fork/module/Php/index.ts` and `master:src/fork/module/Mysql/index.ts`: FlyEnv's static PHP directories have a distinct prefix, and PHP can expose a CLI binary, an FPM binary, or both. MySQL's service executable is `mysqld`. See the [inventory definitions](../../modules/inventory/modules.go) for the supported discovery layouts.
