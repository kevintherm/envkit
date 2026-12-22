---
title: Move from FlyEnv
description: Review sites, projects, startup groups, and compatible database data before moving a FlyEnv workspace.
permalink: /migration/
---

## Preview a workspace migration

Start with the read-only preview. It shows available sites, conflicts, custom rules that need review, and databases that can be considered for a separate import.

```sh
envkit migrate flyenv
envkit migrate flyenv --manifest ./flyenv-workspace.json
envkit migrate flyenv --manifest ./flyenv-workspace.json --apply
```

Use `--json` for scripting. The manifest adds project profiles and ordered startup groups, including runtime and service versions. Leave it out to review the site files directly. The apply step skips conflicting entries and keeps group ordering. A group with an unsupported member is held for review. The importer can translate generated HTTP proxy rules from nginx site files. Review custom rewrites and verify the imported sites against your apps.

For sites alone, the original command is still available.

```sh
envkit site import-flyenv
envkit site list
```

The importer reads FlyEnv's virtual-host files and writes entries into envkit's configuration. Review the imported document roots and PHP choices before starting the web server. Keep the project files at their existing paths or add sites with the paths you want to use.

## Export desktop project and group records

FlyEnv stores these records in its browser database. In the desktop app's developer console, the following snippet reads the workspace and copies a JSON manifest to the clipboard. Save it to a local `flyenv-workspace.json` file before running the preview.

```js
(async () => {
  const name = 'localforage'
  if (!(await indexedDB.databases()).some(db => db.name === name)) {
    throw new Error('FlyEnv workspace database is unavailable')
  }
  const db = await new Promise((resolve, reject) => {
    const open = indexedDB.open(name)
    open.onsuccess = () => resolve(open.result)
    open.onerror = () => reject(open.error)
  })
  const exportData = { projects: [], groups: [] }
  try {
    await new Promise((resolve, reject) => {
      const tx = db.transaction('keyvaluepairs', 'readonly')
      const request = tx.objectStore('keyvaluepairs').openCursor()
      tx.oncomplete = resolve
      tx.onerror = () => reject(tx.error)
      request.onsuccess = () => {
        const cursor = request.result
        if (!cursor) return
        const key = String(cursor.key)
        if (key === 'flyenv-startup-groups') {
          exportData.groups = cursor.value?.data?.groups ?? []
        }
        const match = /^flyenv-(.+)-projects$/.exec(key)
        if (match && Array.isArray(cursor.value)) {
          for (const { envVar, ...project } of cursor.value) {
            exportData.projects.push({ ...project, typeFlag: match[1] })
          }
        }
        cursor.continue()
      }
    })
    copy(JSON.stringify(exportData, null, 2))
  } finally {
    db.close()
  }
})()
```

The import preview flags privileged commands, shell expressions, inline environment settings and unavailable module types. Set those projects up explicitly as [project profiles]({{ '/projects/' | relative_url }}).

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
