# FlyEnv startup groups

Sources (2026-12-21): `legacy:src/render/components/StartupGroup/` (`Module.ts`, `type.ts`, `class/StartupGroupManager.ts`) and `legacy:src/render/components/Aside/groupService.ts`.

- A group is a named, ordered list of items. There are two item types:
  - `service-version`: a module plus the binary path of a specific installed version.
  - project: a module plus a project ID, used for language projects such as RoadRunner apps.
- While a run is executing, the group can't be hidden or edited. FlyEnv surfaces a "busy" warning instead.
- Groups can be started from the tray and from the sidebar.

## For devkit

- A group item is `<module>@<version-or-major.minor>`. It's stored by version, not by binary path, so that upgrading a keg doesn't break the group.
- `group up` starts the items in order and `group down` stops them in reverse order. Each item reports its own `Outcome`, following the failure semantics in [conventions.md](../conventions.md#failure-semantics).
- The project item type is deferred until RoadRunner (P3) lands.
