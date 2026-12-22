---
title: Develop a Vite and Go app
description: Run Vite and a live-rebuilding Go backend behind one local HTTPS hostname.
permalink: /development/
---

`envkit dev` runs a Vite frontend and a Go backend together behind HTTPS. Vite keeps hot reload, and envkit rebuilds and restarts the Go backend whenever a Go file changes.

Use a [project profile]({{ '/projects/' | relative_url }}) when envkit should run your own command. When you run your app yourself, you can [add HTTPS and routes](#run-app-commands-yourself) separately.

| Path | Goes to |
|---|---|
| `/api`, `/api/*`, and any `--backend-path` you add | the Go backend |
| everything else, including the HMR WebSocket | `npm run dev` (Vite) |

Install nginx, Apache, Caddy, or FrankenPHP. Make `go` and `npm` available on your `PATH`.

## Run app commands yourself

Start React with `npm run dev` and start Go with Air, `go run`, or a built binary. Open the URL Vite prints if localhost is enough. If you want a hostname and HTTPS, add a site once:

```sh
envkit site add app.test . --tls --start \
  --proxy /=http://127.0.0.1:5173 \
  --proxy /api=http://127.0.0.1:3001
```

Run `envkit site up app.test` whenever the proxy needs starting. Allow `app.test` in Vite's host settings, use relative `/api` URLs in React, and keep the same listening addresses when you switch Go commands. Follow [the site guide]({{ '/services/' | relative_url }}#trust-the-local-ca) for first-time certificate trust and portless HTTPS.

For a PHP HTTPS site using Vite, give the Vite development server its own HTTPS origin so PHP continues to handle the app's routes:

```sh
envkit site add vite.modern.test . --tls --start --proxy /=http://127.0.0.1:5173
```

Bind Vite to loopback on a fixed port, allow the Vite hostname, and configure the app's Vite integration to advertise that HTTPS origin for its development assets. Allow the PHP site's origin in Vite's CORS settings when it loads assets across origins, and use the Vite hostname for the hot-reload WebSocket. Include the configured HTTPS port in both origins when using port numbers. [Vite server options](https://vite.dev/config/server-options)

## How a request flows

1. The browser resolves `myapp.test` through envkit's block in `/etc/hosts`.
2. The configured web server terminates HTTPS with envkit's local CA and picks the site by hostname.
3. Backend paths go to Go on `127.0.0.1:3001`. Everything else goes to Vite on `127.0.0.1:5173`.
4. When a Go input changes, envkit builds a new binary. The old backend keeps serving until the build succeeds, then the new one replaces it.

With nginx, the backend's own upload limits apply to development sites.

## 1. Prepare the project

The backend must listen on the address envkit passes it. It receives `ADDR` (for example `127.0.0.1:3001`), plus `HOST` and `PORT`:

```go
http.ListenAndServe(os.Getenv("ADDR"), mux)
```

If your backend loads a `.env` file, use a loader that keeps existing variables, such as `godotenv.Load`, so envkit's `PORT` wins.

Point the frontend at the site's own origin. Relative URLs such as `fetch('/api/users')` need no setting. If the project reads an absolute API URL, override it for the session. Vite gives existing environment variables priority over `.env` files:

```sh
VITE_API_URL=https://myapp.test/api
```

If the backend checks CORS or CSRF origins, add `https://myapp.test` to its allowed list the same way.

Any absolute URL the backend builds must use `https://myapp.test`, for example links to uploaded files. Otherwise the browser bypasses envkit and talks to the backend port directly.

## 2. Register the site once

From the directory that holds your frontend and backend folders:

```sh
envkit dev init myapp.test --frontend web --backend api
envkit site setup myapp.test --trust --restart
```

Replace `myapp.test` with your chosen hostname, such as `app.localhost` or a name you manage like `app.dev.example.com`. Use the same hostname with `envkit boot` on Linux.

| Flag | Default | Use it when |
|---|---|---|
| `--go-package` | `.` | the main package lives elsewhere, such as `./cmd/server` |
| `--server` | `nginx` | you want `apache`, `caddy`, or `frankenphp` to serve the site |
| `--frontend-port`, `--backend-port` | `5173`, `3001` | another development site already uses those ports |
| `--backend-path` | none | Go also serves paths outside `/api` (repeatable) |
| `--redirect-https` | off | you have [portless forwarding]({{ '/services/' | relative_url }}#run-multiple-nginx-sites-without-port-numbers) and want HTTP requests to open the HTTPS URL |
| `--replace` | off | you're changing a site that's already registered |

`envkit hosts sync` updates `/etc/hosts` and asks for your administrator password.

### Use an existing hostname mapping

If DNS or your hosts file already points the hostname to the local listener or port forward, register it with `envkit dev init`. Run `envkit ca trust` if your browser still needs to trust the envkit CA. Restart the selected web server if it's already running so it picks up the new site.

### Send more paths to Go

A backend that serves uploaded files from local disk often uses paths outside `/api`. Add each prefix:

```sh
envkit dev init myapp.test --frontend web --backend api \
  --backend-path /storage --backend-path /storage-upload
```

Each prefix matches the path itself and everything below it. `/storage` matches `/storage` and `/storage/a.png`, but not `/storage-upload` or `/storagefoo`, so list each one. `/api` always goes to Go.

### Change a registered site

Run `dev init` again with `--replace` and the full set of flags. Flags you leave out return to their defaults. Then restart the selected web server and any running `envkit dev`:

```sh
envkit dev init myapp.test --replace --frontend web --backend api --backend-path /storage
envkit restart nginx
```

## 3. Run it

```sh
envkit dev myapp.test
```

Add any overrides from step 1 in front of the command. Open `https://myapp.test/`. If you haven't set up [portless forwarding]({{ '/services/' | relative_url }}#run-multiple-nginx-sites-without-port-numbers), add the selected web server's HTTPS port to the URL.

- Saving a `.go` file, `go.mod`, `go.sum`, or `.env` rebuilds and restarts the backend. envkit checks for changes every 400 ms.
- If a build fails, envkit prints the compiler error and keeps the previous backend running until the next save.
- Vite output and Go output share the terminal. Press Ctrl-C to stop Vite, the backend and their child processes.

The command starts the web server if needed and leaves it running after you exit. If the hostname doesn't resolve to the address envkit manages, `envkit dev` prints a warning at startup. Run `envkit hosts sync` and reload the page.

## Start a development site at boot on Fedora

Complete [Fedora certificate trust and loopback forwarding]({{ '/services/' | relative_url }}#trust-the-ca-on-fedora) before enabling a portless site at boot. Make sure the backend listens on loopback as described in [Prepare the project](#1-prepare-the-project). Use `--redirect-https` when registering the site if you want bare hostnames to open over HTTPS.

On Linux with systemd, enable the development site as a user service. Make sure the user service can find `go` and `npm` on its `PATH`. Put app-specific overrides such as `VITE_API_URL=/api` in an environment file if your app needs them.

```sh
envkit boot enable myapp.test --linger --now --env-file ./dev.env \
  --wait-firewalld --wait-port 3306
journalctl --user -u envkit-site-myapp.test.service -f
```

Use `--wait-firewalld` if the site depends on its port forwarding. Use `--wait-port` for an existing local dependency such as MySQL. The user service retries startup until the dependency accepts TCP connections. `--linger` starts the user manager at boot before sign-in. Disable the service with `envkit boot disable myapp.test --now`. [systemd loginctl reference](https://www.freedesktop.org/software/systemd/man/latest/loginctl.html).

## Troubleshooting

| Symptom | Fix |
|---|---|
| The browser can't find the site | Run `envkit hosts sync`. If it still fails, reload or restart the browser to clear its cached lookup. |
| A backend URL returns the frontend's HTML | Add its prefix with `--backend-path`, using `--replace`. |
| Requests fail with 403 | The backend's allowed-origin list lacks `https://myapp.test`. |
| `envkit dev` stops because a port is in use | Pick other ports with `--replace`, or stop the process it names. |

`envkit site list` shows development sites with `dev:` in the root column. Remove one with `envkit site rm myapp.test`.
