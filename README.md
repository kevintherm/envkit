# envkit

A Go CLI for managing local web servers, runtimes, databases, and supporting services. envkit focuses on macOS, with Linux as a secondary target, and can run alongside FlyEnv.

[Documentation](https://kevintherm.github.io/envkit/) · [Supported modules](https://kevintherm.github.io/envkit/modules/#supported-modules) · [Legacy FlyEnv source](https://github.com/kevintherm/envkit/tree/legacy)

## Install from source

Install the Go version specified in [go.work](go.work), then run:

```sh
git clone https://github.com/kevintherm/envkit.git
cd envkit
./scripts/install.sh
envkit status
```

If your shell can't find `envkit`, add `$HOME/.local/bin` to your PATH. Start with the [getting-started guide](https://kevintherm.github.io/envkit/getting-started/).

## Common workflows

- [Preview a FlyEnv migration](https://kevintherm.github.io/envkit/migration/) before importing sites, projects, or startup groups.
- [Run project commands with pinned runtimes](https://kevintherm.github.io/envkit/projects/) and include them in startup groups.
- [Serve a Vite and Go app](https://kevintherm.github.io/envkit/development/) with hot reload, local HTTPS, and optional Linux boot startup.

The original FlyEnv TypeScript tree lives on the `legacy` branch. See [AGENTS.md](AGENTS.md) for development checks and repository conventions.
