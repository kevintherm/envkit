---
title: Develop a Vite and Go app
description: Run Vite and a live-rebuilding Go backend behind one local HTTPS hostname.
permalink: /development/
---

`envkit dev` runs a Vite frontend and a Go backend together behind nginx HTTPS. Vite keeps hot reload, and envkit rebuilds and restarts the Go backend whenever a Go file changes.

| Path | Goes to |
|---|---|
| `/api` and `/api/*` | the Go backend |
| everything else, including the HMR WebSocket | `npm run dev` (Vite) |

You need nginx, `go`, and `npm` on your `PATH`. Call your API with relative URLs such as `fetch('/api/users')`, so the browser stays on one origin.

## Set up a project once

From the directory that holds your `web` and `api` folders:

```sh
envkit dev init myapp.test --frontend web --backend api
envkit hosts sync
envkit restart nginx
```

Use `--go-package ./cmd/server` when the main package isn't at the backend root. The defaults are Vite on `127.0.0.1:5173` and Go on `127.0.0.1:3001`. Set `--frontend-port` and `--backend-port` to give each development site its own pair.

The backend must listen on the address envkit passes it. It receives `ADDR` (for example `127.0.0.1:3001`), plus `HOST` and `PORT`:

```go
http.ListenAndServe(os.Getenv("ADDR"), mux)
```

## Run it

```sh
envkit dev myapp.test
```

Open `https://myapp.test/`. If you haven't set up [portless nginx sites]({{ '/services/' | relative_url }}#run-multiple-nginx-sites-without-port-numbers), add nginx's HTTPS port to the URL.

- Saving a `.go` file, `go.mod`, `go.sum`, or `.env` rebuilds and restarts the backend. envkit checks for changes every 400 ms.
- If a build fails, envkit prints the compiler error and keeps the previous backend running until the next save.
- Vite output and Go output share the terminal. Press Ctrl-C to stop Vite, the backend and their child processes.

The command starts nginx if needed and leaves it running after you exit. If the hostname doesn't resolve to the address envkit manages, `envkit dev` prints a warning at startup. Run `envkit hosts sync` and reload the page.

`envkit site list` shows development sites with `dev:` in the root column. Remove one with `envkit site rm myapp.test`.
