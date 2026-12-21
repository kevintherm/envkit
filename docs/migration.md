---
title: Move from FlyEnv
description: Review sites and copy compatible database data while keeping the original FlyEnv installation intact.
permalink: /migration/
---

## Review imported sites

```sh
envkit site import-flyenv
envkit site list
```

The importer reads FlyEnv's virtual-host files and writes entries into envkit's configuration. Review the imported document roots and PHP choices before starting the web server. Keep the project files at their existing paths or add sites with the paths you want to use.

## Check database eligibility

```sh
envkit data list-flyenv
envkit versions mysql
envkit versions postgresql
```

The importer requires a compatible selected version and an empty destination. Keep a backup and stop the matching database on both sides before importing. Connect your application to envkit's port after verifying the copied data.

```sh
envkit data import-flyenv mysql
envkit start mysql
```

Use `postgresql` in both commands for PostgreSQL. The import copies the data, including the existing database accounts. FlyEnv's copy remains available. Review service configuration differences such as SQL modes and ports separately. See [the import decision](https://github.com/kevintherm/envkit/blob/main/docs/decisions/0012-flyenv-data-import.md) for the compatibility rules.
