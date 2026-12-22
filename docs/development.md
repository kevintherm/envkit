---
title: Develop a Vite and Go app
description: Run Vite and a live-rebuilding Go backend behind one local HTTPS hostname.
permalink: /development/
---

`envkit dev` runs a Vite frontend and a Go backend together behind nginx HTTPS. Vite keeps hot reload, and envkit rebuilds and restarts the Go backend whenever a Go file changes.

| Path | Goes to |
|---|---|
| `/api`, `/api/*`, and any `--backend-path` you add | the Go backend |
| everything else, including the HMR WebSocket | `npm run dev` (Vite) |

You need nginx, `go`, and `npm` on your `PATH`.

## How a request flows

1. The browser resolves `myapp.test` through envkit's block in `/etc/hosts`.
2. nginx terminates HTTPS with envkit's local CA and picks the site by hostname.
3. Backend paths go to Go on `127.0.0.1:3001`. Everything else goes to Vite on `127.0.0.1:5173`.
4. When a Go input changes, envkit builds a new binary. The old backend keeps serving until the build succeeds, then the new one replaces it.

nginx doesn't cap request bodies for development sites, so the backend enforces its own upload limits.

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
envkit hosts sync
envkit restart nginx
```

| Flag | Default | Use it when |
|---|---|---|
| `--go-package` | `.` | the main package lives elsewhere, such as `./cmd/server` |
| `--frontend-port`, `--backend-port` | `5173`, `3001` | another development site already uses those ports |
| `--backend-path` | none | Go also serves paths outside `/api` (repeatable) |
| `--redirect-https` | off | you have [portless forwarding]({{ '/services/' | relative_url }}#run-multiple-nginx-sites-without-port-numbers) and want HTTP requests to open the HTTPS URL |
| `--replace` | off | you're changing a site that's already registered |

`envkit hosts sync` updates `/etc/hosts` and asks for your administrator password.

### Send more paths to Go

A backend that serves uploaded files from local disk often uses paths outside `/api`. Add each prefix:

```sh
envkit dev init myapp.test --frontend web --backend api \
  --backend-path /storage --backend-path /storage-upload
```

Each prefix matches the path itself and everything below it. `/storage` matches `/storage` and `/storage/a.png`, but not `/storage-upload` or `/storagefoo`, so list each one. `/api` always goes to Go.

### Change a registered site

Run `dev init` again with `--replace` and the full set of flags. Flags you leave out return to their defaults. Then restart nginx and any running `envkit dev`:

```sh
envkit dev init myapp.test --replace --frontend web --backend api --backend-path /storage
envkit restart nginx
```

## 3. Run it

```sh
envkit dev myapp.test
```

Add any overrides from step 1 in front of the command. Open `https://myapp.test/`. If you haven't set up [portless nginx sites]({{ '/services/' | relative_url }}#run-multiple-nginx-sites-without-port-numbers), add nginx's HTTPS port to the URL.

- Saving a `.go` file, `go.mod`, `go.sum`, or `.env` rebuilds and restarts the backend. envkit checks for changes every 400 ms.
- If a build fails, envkit prints the compiler error and keeps the previous backend running until the next save.
- Vite output and Go output share the terminal. Press Ctrl-C to stop Vite, the backend and their child processes.

The command starts nginx if needed and leaves it running after you exit. If the hostname doesn't resolve to the address envkit manages, `envkit dev` prints a warning at startup. Run `envkit hosts sync` and reload the page.

## Start a development site at boot on Fedora

Complete [Fedora certificate trust and loopback forwarding]({{ '/services/' | relative_url }}#trust-the-ca-on-fedora) before enabling a portless site at boot. Make sure the backend listens on loopback as described in [Prepare the project](#1-prepare-the-project). Use `--redirect-https` when registering the site if you want bare hostnames to open over HTTPS.

Save this example as `~/.config/systemd/user/envkit-myapp.service`. Adjust the project directory, site name, and environment variables for your app. Make sure the user service can find `go` and `npm` on its `PATH`.

```ini
[Unit]
Description=Local development site for myapp
StartLimitIntervalSec=0

[Service]
WorkingDirectory=%h/Work/myapp
Environment=VITE_API_URL=/api
Environment=ALLOWED_ORIGINS=https://myapp.test
ExecStartPre=/usr/bin/systemctl is-active --quiet firewalld.service
ExecStartPre=/usr/bin/mysqladmin --no-defaults --connect-timeout=2 --protocol=TCP --host=127.0.0.1 --port=3306 --silent ping
ExecStart=%h/.local/bin/envkit dev myapp.test
Restart=on-failure
RestartSec=10s
KillMode=mixed
TimeoutStopSec=20s

[Install]
WantedBy=default.target
```

This unit waits for firewalld and a local MySQL listener before launching the app. Remove or change the MySQL check based on the database your project uses. If MySQL is managed separately, the app retries until that instance is available.

```sh
loginctl enable-linger "$USER"
systemctl --user daemon-reload
systemctl --user enable --now envkit-myapp.service
journalctl --user -u envkit-myapp.service -f
```

Lingering starts the user service manager at boot, even before sign-in. [systemd loginctl reference](https://www.freedesktop.org/software/systemd/man/latest/loginctl.html).

## Troubleshooting

| Symptom | Fix |
|---|---|
| The browser can't find the site | Run `envkit hosts sync`. If it still fails, reload or restart the browser to clear its cached lookup. |
| A backend URL returns the frontend's HTML | Add its prefix with `--backend-path`, using `--replace`. |
| Requests fail with 403 | The backend's allowed-origin list lacks `https://myapp.test`. |
| `envkit dev` stops because a port is in use | Pick other ports with `--replace`, or stop the process it names. |

`envkit site list` shows development sites with `dev:` in the root column. Remove one with `envkit site rm myapp.test`.
