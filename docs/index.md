---
title: Local development with envkit
description: Manage web servers, runtimes, databases, and tools from your terminal.
permalink: /
---

<div class="intro-links">
  <a class="primary" href="{{ '/getting-started/' | relative_url }}">Get started</a>
  <a href="{{ '/modules/' | relative_url }}">Browse modules</a>
</div>

```sh
envkit modules
envkit status
```

## What you can do

- [Install and select versions]({{ '/modules/' | relative_url }}) of runtimes and services from supported archives or Homebrew.
- [Run local services and sites]({{ '/services/' | relative_url }}) with per-project hostnames, HTTPS, and startup groups.
- [Bring over FlyEnv sites and databases]({{ '/migration/' | relative_url }}) when you're ready to switch a project.
- [Connect tools through MCP]({{ '/automation/' | relative_url }}) or use JSON output from shell scripts.

envkit is developed primarily for macOS. Linux is a secondary target. The Go CLI lives on `main`, and the [original FlyEnv source](https://github.com/kevintherm/envkit/tree/legacy) lives on `legacy`. See the [project scope](https://github.com/kevintherm/envkit/blob/main/docs/scope.md) for the full list of modules.
