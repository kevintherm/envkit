---
title: Getting started
description: Build envkit from source and run your first local service.
permalink: /getting-started/
---

## Install the CLI

Install Git and the Go version listed in the [workspace file](https://github.com/kevintherm/envkit/blob/main/go.work). Then run:

```sh
git clone https://github.com/kevintherm/envkit.git
cd envkit
./scripts/install.sh
envkit --help
```

The script builds `envkit` into `~/.local/bin`. If the command is missing, add this line to your shell profile and open a new terminal:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

To rebuild after an update, run `git pull --ff-only` and `./scripts/install.sh` from the checkout.

## Serve a directory

HTTP Serve is built into envkit. The example assumes you're in the directory you want to serve. It uses a temporary envkit home and listens only on loopback.

```sh
(
  export ENVKIT_HOME="$(mktemp -d)"
  envkit config set http-serve.root "$PWD"
  envkit start http-serve --port 18090
  curl http://127.0.0.1:18090/
  envkit status http-serve
  envkit stop http-serve
)
```

Use a directory with an `index.html` file to see a page at `/`. If the port is occupied, choose a different port for both `start` and `curl`.

## Choose where envkit stores state

On a fresh setup, the default home is `~/Library/EnvKit` on macOS or `~/.local/share/envkit` on Linux. If you used the previous `devkit` CLI, envkit can reuse its existing home. Set `ENVKIT_HOME` explicitly to keep a separate configuration, logs, and data directory. See [the rename decision](https://github.com/kevintherm/envkit/blob/main/docs/decisions/0014-envkit-name.md) for precedence and compatibility.
