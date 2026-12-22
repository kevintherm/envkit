---
title: Services and sites
description: Run services on local ports, serve a project, and manage a stack as a group.
permalink: /services/
---

## Start and stop a service

Use `envkit status` to see which services have an installed binary. With Redis installed, this example uses an explicit local port:

```sh
envkit start redis --port 16379
envkit status redis
envkit stop redis
```

A port override applies to that start. To save a service setting, use `envkit config set`, then restart the service. For an occupied port, inspect the reported process and choose an unused port.

Use `envkit doctor --module redis` to check discovery and its main port. Use `envkit logs redis --follow` for the running log or `envkit logs redis --lines 20` for a snapshot.

## Serve a local site

With nginx installed, create a document root and bring up a site:

```sh
mkdir -p public
printf '<h1>It works</h1>\n' > public/index.html
envkit site add demo.test ./public --start
envkit site up demo.test
```

Run `site add` once and `site up` whenever the site needs starting. Envkit starts any missing dependencies, applies the web configuration, and syncs its hosts file block. The hosts update asks for administrator access when the block needs to change. Use `--no-hosts` when you manage name resolution yourself.

If a dependency fails, Envkit leaves services that already started running and stops before applying the web configuration. Fix the error and rerun `site up`. Nginx reloads without replacing its master process. The other supported web servers restart when their generated configuration changes. [Implementation](https://github.com/kevintherm/envkit/blob/main/core/usecase/site_up.go)

### PHP and shared services

Install or discover nginx, MySQL, and the matching PHP-FPM version first. Use a development hostname under your own domain if you want a local `.com` name:

```sh
envkit site add legacy.dev.example.com ./public --php 7.4 --with mysql --tls --start --trust
envkit site up legacy.dev.example.com
```

For a PHP 8.3 project with Redis, run the same workflow from its project directory:

```sh
envkit site add modern.test ./public --php 8.3 --with mysql,redis --tls --start
envkit site up modern.test
npm run dev
```

The site chooses its own PHP-FPM version, so both sites can share nginx while using different PHP versions. The additional services are shared, so both can use the same MySQL process. Configure the app's database and Redis connection in the app itself. If you already run MySQL independently, leave it out of `--with`. Check whether your platform has PHP 7.4 and the extensions your app needs before using the legacy example.

Use [the Vite guide]({{ '/development/' | relative_url }}#run-app-commands-yourself) if the PHP site needs to load Vite's development assets over HTTPS.

### Trust the local CA

Pass `--trust` on the first TLS site to install the envkit CA into system trust with administrator approval. Later sites using that CA reuse the trust. To trust an existing site's CA, run `envkit site up <site> --trust`. For a single client, use the public PEM path printed by `envkit ca init`. Envkit supports system trust on macOS, Fedora, and Linux distributions with Debian-style certificate stores.

### Trust the CA on Fedora

Fedora uses its [shared certificate store](https://fedoraproject.org/wiki/Features/SharedSystemCertificates:Testing#How_to_add_a_systemwide_CA). The standalone `envkit ca trust` command works before a site is registered.

```sh
envkit site setup demo.test --trust --restart
envkit doctor demo.test
```

`site setup` syncs the managed hosts entries and asks for administrator access when updating system trust or hostnames. The restart flag applies the site configuration to its web server.

### Route a path to another local service

```sh
envkit site add demo.test "$PWD/public" --server caddy --tls \
  --proxy /api=http://127.0.0.1:3001
```

You can repeat `--proxy` on nginx, Apache, Caddy, or FrankenPHP. Each rule maps a path segment and everything under it to an HTTP origin and preserves the request path and query. The longest matching rule wins. The root handles requests that match no proxy rule. Apache WebSocket proxying uses Apache 2.4.47 or newer. To update the rules and bring them up immediately, pass the site's full configuration again with `site add --replace --start`.

## Run multiple nginx sites without port numbers

Set up a local forward from ports 80 and 443 on a dedicated loopback address to nginx's configured HTTP and HTTPS ports. Once the forward is running, set the address in envkit once. Use the address from your setup in place of `127.0.0.2` if it differs.

```sh
envkit config set nginx.hosts-address 127.0.0.2
```

After forwarding is configured, register and start each site as usual:

```sh
envkit site add another.test ./public --php 8.3 --tls --start
```

Open `https://another.test/` after trusting the local CA. Without forwarding, use the configured HTTPS port at the default loopback address. Nginx selects the site by hostname, so its sites and aliases can share one forwarding address. Sites on other web servers keep their own configured addresses.

To run a Vite frontend and a live-rebuilding Go backend at one of these hostnames, see [Develop a Vite and Go app]({{ '/development/' | relative_url }}).

### Forward loopback traffic with firewalld on Fedora

This Fedora 44 example forwards a dedicated loopback address to nginx's default listener ports. Choose an unused address, and adjust the destination ports if you changed nginx's listeners. Run the rules once for the running firewall and once for the next boot. This example uses firewalld's [deprecated direct interface](https://firewalld.org/documentation/man-pages/firewalld.direct.html).

```sh
forward_envkit() {
  sudo firewall-cmd "$@" --direct --add-rule ipv4 nat OUTPUT 0 \
    -d 127.0.0.2/32 -p tcp --dport 80 -j DNAT --to-destination 127.0.0.1:8080
  sudo firewall-cmd "$@" --direct --add-rule ipv4 nat OUTPUT 0 \
    -d 127.0.0.2/32 -p tcp --dport 443 -j DNAT --to-destination 127.0.0.1:8443
}
forward_envkit
forward_envkit --permanent
```

Set `nginx.hosts-address` to the forwarding address, then run `envkit hosts sync`. If another web server serves `127.0.0.1` on ports 80 or 443, requests to that address still go to that server.

Use `envkit doctor demo.test --portless` to check the forwarded listener and HTTPS certificate.

## Group a stack

Once nginx and Redis are installed, put them in a named group:

```sh
envkit group create web
envkit group add web nginx redis
envkit group up web
envkit group down web
```

A group starts services in member order, skips already-running members, and stops starting new members at the first failure by default. Imported groups preserve FlyEnv's continue-on-failure setting. Services that started successfully keep running. Fix the reported failure and run `envkit group up` again to resume.

Group shutdown attempts every member in reverse order. Services use their configured ports.
