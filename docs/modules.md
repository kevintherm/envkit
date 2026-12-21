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

`modules` lists the supported components. `versions` lists local binaries, and `--online` queries the catalog for a module. Releases and package layouts depend on the operating system and architecture. See the [module inventory](https://github.com/kevintherm/envkit/blob/main/docs/scope.md) for the full scope.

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
