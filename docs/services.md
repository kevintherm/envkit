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

With nginx installed, create a document root and add a virtual host:

```sh
mkdir -p public
printf '<h1>It works</h1>\n' > public/index.html
envkit site add demo.test "$PWD/public"
envkit start nginx --port 18080
curl -H 'Host: demo.test' http://127.0.0.1:18080/
envkit stop nginx
```

From a browser, run `envkit hosts sync` to map `demo.test` to loopback, then open your local URL while nginx is running. Updating the system hosts file can require administrator access.

To create a TLS site, pass `--tls` when adding it. You can trust the envkit CA on macOS with `envkit ca trust`, or use the PEM path printed by `envkit ca init` for a specific client. For PHP projects, add the site with a PHP major.minor selector such as `--php 8.3` and start the matching PHP-FPM service.

### Trust the CA on Fedora

Use `envkit ca trust` to install the public CA from your current `ENVKIT_HOME` into Fedora's system trust store. The same command supports Debian-style certificate stores. [Fedora shared certificates](https://fedoraproject.org/wiki/Features/SharedSystemCertificates:Testing#How_to_add_a_systemwide_CA).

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

You can repeat `--proxy` on nginx, Apache, Caddy, or FrankenPHP. Each rule maps a path segment and everything under it to an HTTP origin and preserves the request path and query. The longest matching rule wins. The root handles requests that match no proxy rule. Apache WebSocket proxying uses Apache 2.4.47 or newer. To update the rules, pass the site's full configuration again with `site add --replace` and restart its web server.

## Run multiple nginx sites without port numbers

Set up a local forward from ports 80 and 443 on a dedicated loopback address to nginx's configured HTTP and HTTPS ports. Once the forward is running, set the address in envkit once. Use the address from your setup in place of `127.0.0.2` if it differs.

```sh
envkit config set nginx.hosts-address 127.0.0.2
```

For each site, register its document root, sync the hostnames, and restart nginx to load the virtual host. This example uses a Laravel project's `public` directory and expects PHP-FPM 8.3 to be running.

```sh
envkit site add another.test "$PWD/public" --php 8.3 --tls
envkit hosts sync
envkit restart nginx
```

Open `https://another.test/` after trusting the local CA. For a static site, omit `--php` and point to the directory containing `index.html`. nginx selects the site by hostname, so its sites and aliases can share the forwarding address. Sites on other web servers keep their own configured addresses.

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
