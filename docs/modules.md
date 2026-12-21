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

| Module | Kind | Install path |
|---|---|---|
| `nginx` | Web server | Archive or Homebrew |
| `php` | Runtime and PHP-FPM service | Archive or Homebrew |
| `mysql` | Database | Archive or Homebrew |
| `postgresql` | Database | Homebrew |
| `redis` | Data store | Homebrew |
| `apache` | Web server | Homebrew formula `httpd` |
| `caddy` | Web server | Archive or Homebrew |
| `frankenphp` | Web server with embedded PHP | Archive |
| `http-serve` | Static file server | Built in |
| `node` | Runtime | Archive or Homebrew |
| `go` | Toolchain | Archive or Homebrew |
| `java` | Runtime and JDK | Archive or Homebrew formula `openjdk` |
| `rust` | Toolchain | Homebrew |
| `swoole-cli` | Runtime | Archive |
| `roadrunner` | PHP application server | Archive |
| `mkcert` | Local certificate tool | Archive or Homebrew |
| `dns` | DNS server | Built in |
| `numa` | DNS server | Archive |
| `cloudflared` | Tunnel client | Archive or Homebrew |
| `cloudflare-tunnel` | Managed tunnel service | Uses the `cloudflared` install |
| `mailpit` | Local mail catcher | Archive or Homebrew |
| `pure-ftpd` | FTP server | Homebrew. Starting the service requires sudo. |
| `ftp-srv` | FTP server | Built in |
| `minio` | Object storage | Archive |
| `rustfs` | Object storage | Archive |
| `podman` | Container management | Homebrew |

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
