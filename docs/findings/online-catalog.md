# Online version catalog and download sources

Sources: `legacy:src/fork/module/Base/index.ts` (`_fetchOnlineVersion`) and a live `curl` on 2026-12-21.

## one-env catalog API

```
POST https://api.one-env.com/api/version/fetch
Content-Type: application/json
{"app":"<flag>","os":"mac|linux|win","arch":"arm|x86"}

-> {"code":200,"msg":"ok","data":[
     {"url":"...","version":"1.28.0","mVersion":"1.28","versionSort":"1.28.0"}, ...]}
```

- Verified live for `nginx` and `php` on mac/arm.
- The API is run by FlyEnv's author. Treat it as **optional**: fall back to Homebrew, and fail with a clear message when it's unreachable. Never block discovery of installed versions on it.
- Flags used by the in-scope modules:
  - web servers: `nginx`, `apache`, `caddy`, `frankenphp`
  - languages: `php`, `golang`, `java`, `rust`, `swoole-cli`, `roadrunner`
  - data stores: `redis`, `mysql`, `postgresql`, `minio`, `rustfs`
  - networking and mail: `mkcert`, `numa`, `cloudflare-tunnel` (used by Cloudflared), `mailpit`

## Upstream artifacts behind the catalog (observed URLs)

- nginx: `github.com/jingjingxyk/build-static-nginx/releases/.../nginx-<v>-macos-arm64.tar.xz`
- php: `dl.static-php.dev/static-php-cli/bulk/php-<v>-fpm-macos-aarch64.tar.gz`

## Sources outside the catalog

- Node: `https://nodejs.org/dist/` (its index plus `node-v<v>-<os>-<arch>` tarballs).
- Podman image tags:
  - `https://flyenv.com/static/podman/allImagesTags.json`
  - the Docker Hub API (`hub.docker.com/v2/repositories/<repo>/tags`)
  - the Quay API
- Cloudflare tunnel: the Cloudflare API v4 (`api.cloudflare.com/client/v4`), which needs a user token.
- Pure-FTPd, the DNS server and ftp-srv don't use the catalog. The DNS server and ftp-srv were in-process JS in FlyEnv and become native Go in devkit.

On 2026-12-21, the nginx query from the Go CLI returned HTTP 201 with application code 200. The [catalog adapter](../../infra/online/catalog.go) handles the HTTP status and application code independently.

## Installer verification on macOS arm64

2026-12-21, catalog queries, release metadata, scratch installs and FlyEnv reference on `legacy`.

- The nginx release above and mkcert's v1.4.4 GitHub release had no asset digest in GitHub release metadata. Scratch tests used hashes from separate downloads to verify the explicit-checksum flow. Those hashes were not independently published by the maintainers.
- FlyEnv's `Php/index.ts` gets the CLI URL by replacing the FPM marker in the URL and installs the binaries into distinct subdirectories. Its `Rust/index.ts` executes the distribution's install script after extraction. The Rust catalog also returned an x86-64 archive for this arm64 Mac. Use Homebrew for Rust here.
- The catalog returned no results for the Mac for Apache, PostgreSQL and Redis. Homebrew offers the PostgreSQL formula with a series in its name. The catalog supplied raw binaries for FrankenPHP and mkcert and a ZIP for RustFS.
