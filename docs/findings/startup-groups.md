# FlyEnv startup groups

Sources (2026-12-21): `legacy:src/render/components/StartupGroup/` (`Module.ts`, `type.ts`, `class/StartupGroupManager.ts`) and `legacy:src/render/components/Aside/groupService.ts`.

- A group is a named, ordered list of items. There are two item types:
  - `service-version`: a module plus the binary path of a specific installed version.
  - project: a module plus a project ID, used for language projects such as RoadRunner apps.
- While a run is executing, the group can't be hidden or edited. FlyEnv surfaces a "busy" warning instead.
- Groups can be started from the tray and from the sidebar. FlyEnv skips running members and skips later starts after a failure unless the group has `continueOnFailure` set (`legacy:src/render/components/StartupGroup/class/StartupGroupRunner.ts`).

## For envkit

- A group item is `<module>@<version-or-major.minor>`. It's stored by version, not by binary path, so that upgrading a keg doesn't break the group.
- See the [services guide](../services.md#group-a-stack) for envkit’s group workflow.
- 2026-12-22, `legacy:src/render/util/Storage.ts` and `legacy:src/render/components/LanguageProjects/Project.ts`. Startup groups and language projects share localForage, with groups wrapped in a `data` property and projects stored as arrays. See [the workspace import decision](../decisions/0017-workspace-migration.md).
