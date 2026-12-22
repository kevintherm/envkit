---
title: Modules and versions
description: Find installed binaries, add a version, and select it for your terminal or service.
permalink: /modules/
---

## See what's available

```sh
envkit modules
envkit status
envkit versions node
envkit versions node --online
```

`modules` lists the supported components. `versions` lists local binaries, and `--online` queries the catalog for a module. Releases and package layouts depend on the operating system and architecture.

## Supported modules

Use the module name exactly as shown. The install paths below are typical on macOS. Check `envkit versions <module> --online` for archives for your platform.

| Module | Kind | Install path | Default ports |
|---|---|---|---|
| `nginx` | Web server | Archive or Homebrew | 8080 HTTP, 8443 HTTPS |
| `php` | Runtime and PHP-FPM service | Archive or Homebrew | Unix socket (PHP-FPM) |
| `mysql` | Database | Archive or Homebrew | 3306 TCP |
| `postgresql` | Database | Homebrew | 5432 TCP |
| `redis` | Data store | Homebrew | 6379 TCP |
| `apache` | Web server | Homebrew formula `httpd` | 8081 HTTP, 8444 HTTPS |
| `caddy` | Web server | Archive or Homebrew | 8082 HTTP, 8445 HTTPS |
| `frankenphp` | Web server with embedded PHP | Archive | 8083 HTTP, 8446 HTTPS |
| `http-serve` | Static file server | Built in | 8090 HTTP |
| `node` | Runtime | Archive or Homebrew | — |
| `go` | Toolchain | Archive or Homebrew | — |
| `java` | Runtime and JDK | Archive or Homebrew formula `openjdk` | — |
| `rust` | Toolchain | Homebrew | — |
| `swoole-cli` | Runtime | Archive | — |
| `roadrunner` | PHP application server | Archive | 8091 HTTP |
| `mkcert` | Local certificate tool | Archive or Homebrew | — |
| `dns` | DNS server | Built in | 10053 TCP/UDP |
| `numa` | DNS server | Archive | 15353 DNS (TCP/UDP), 15380 API |
| `cloudflared` | Tunnel client | Archive or Homebrew | — |
| `cloudflare-tunnel` | Managed tunnel service | Uses the `cloudflared` install | 15081 metrics (HTTP) |
| `mailpit` | Local mail catcher | Archive or Homebrew | 8025 web UI, 1025 SMTP |
| `pure-ftpd` | FTP server | Homebrew. Starting the service requires sudo. | 2121 control, 40100–40199 passive |
| `ftp-srv` | FTP server | Built in | 2122 control, 40200–40299 passive |
| `minio` | Object storage | Archive | 9000 API, 9001 console |
| `rustfs` | Object storage | Archive | 9100 API, 9101 console |
| `podman` | Container management | Homebrew | — |
| `python` | Runtime | Homebrew, pyenv, or distribution package | — |
| `mariadb` | Database | Homebrew, archive, or distribution package | 3307 TCP and a Unix socket |
| `mongodb` | Database | MongoDB Homebrew tap, archive, or distribution package | 27018 TCP |

The table shows envkit-managed defaults. HTTPS ports are used for TLS-enabled sites. A dash means envkit doesn't start a listener for that module. To check the configured port on your machine, run `envkit config get <module>.ports.main`.

Use the envkit name even when the Homebrew formula has a different name. For example, run `envkit install apache --brew` to install `httpd`.

## Install an exact version

```sh
envkit install node 22.16.0
envkit use node 22.16.0
eval "$(envkit env node)"
node --version
```

The archive installer verifies SHA-256 and stores the package under `ENVKIT_HOME`. If a release has no digest that envkit can look up, supply one from a source you trust using `--sha256`. To provide a different HTTPS artifact, use `--url` with `--sha256`. The PHP catalog uses separate FPM and CLI artifacts, so provide both digests in that order when needed.

`use` saves the selected version. Evaluating `envkit env` applies the runtime to the current shell. Services can also be started with a selector such as `nginx@1.28.0`.

## Install with Homebrew

```sh
envkit install redis --brew
envkit versions redis
```

Use Homebrew for a supported formula when an appropriate archive is unavailable. This option uses Homebrew's shared Cellar and accepts the version Homebrew offers. Check the package details with `brew info` before installing it. See [the installer decision](https://github.com/kevintherm/envkit/blob/main/docs/decisions/0013-module-install.md) for handling of linking, dependencies, and existing installations.

### MariaDB and MongoDB

Envkit starts databases from its own data directories and binds their TCP listeners to loopback. A fresh MariaDB initialization uses local Unix-socket authentication. Connect with the `mariadb` client over the socket in your envkit run directory. The MongoDB module starts a standalone local development server, using the `mongod` binary from the MongoDB Community package.
