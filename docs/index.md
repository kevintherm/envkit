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
- [Develop a Vite and Go app]({{ '/development/' | relative_url }}) with hot reload and automatic backend rebuilds behind local HTTPS.
- [Run existing commands with pinned runtimes]({{ '/projects/' | relative_url }}) in a project profile.
- [Review and import a FlyEnv workspace]({{ '/migration/' | relative_url }}) when you're ready to switch a project.
- [Connect tools through MCP]({{ '/automation/' | relative_url }}) or use JSON output from shell scripts.

envkit is developed primarily for macOS. Linux is a secondary target. The Go CLI lives on `main`, and the [original FlyEnv source](https://github.com/kevintherm/envkit/tree/legacy) lives on `legacy`. See the [supported module table]({{ '/modules/#supported-modules' | relative_url }}) for the full list.
