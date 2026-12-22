---
title: Project profiles
description: Select runtime versions and run an existing project with its own environment and ports.
permalink: /projects/
---

Register a project directory and the command you already use. Arguments after `--` are passed directly to the executable. Install the selected runtimes before launching the project.

```sh
envkit project add dashboard "$PWD" --runtime node@22 --port 5173 \
  --env-file .env.local -- npm run dev -- --host 127.0.0.1 --strictPort
envkit project run dashboard
```

Repeat `--runtime` for each toolchain. Use `envkit project env dashboard` to see the runtime exports for the current shell. Use `--replace` with the full profile when you change a registration.

The optional env file accepts literal `NAME=value` assignments, optional `export`, and quoted values. It supports comments and keeps shell expansion disabled. Relative env file paths resolve from the project directory. Profile ports are checked before launch. The first also supplies `HOST`, `PORT` and `ADDR` to the app.

## Run in the background

Background startup waits for the first registered port to accept connections. Include `--port` when registering a project you want to manage as a service.

```sh
envkit project start dashboard
envkit project status dashboard
envkit logs project:dashboard --follow
envkit project stop dashboard
```

Put a project after its dependencies in a startup group with the `project:` prefix.

```sh
envkit group create workstation mysql redis project:dashboard
envkit group up workstation
```

To run a one-off command with the same runtime selection, override the registered command with `envkit project run dashboard -- node --version`. For the paired Vite and Go workflow, see [Develop a Vite and Go app]({{ '/development/' | relative_url }}).
