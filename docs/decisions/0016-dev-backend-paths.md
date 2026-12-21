# 0016: Configurable backend paths for development sites

Status: Accepted (2026-12-21). Supersedes the fixed `/api` route in [ADR 0015](0015-dev-workflow.md).

## Context

A real project served uploaded files from `/storage` and accepted uploads at
`/storage-upload`, outside `/api`. With only `/api` routed, those requests
reached Vite and returned the app's HTML. nginx's default 1 MB body limit would
also have rejected uploads before the backend saw them.

## Decision

- [Development projects](../../core/domain/dev.go) store the backend path
  prefixes. Sites saved before this change have none and keep routing `/api`.
- `envkit dev init --backend-path` adds prefixes, and `/api` is always kept.
  Adding a prefix can't silently stop routing the API.
- The [nginx virtual host](../../modules/nginx/vhost.go) emits an exact and a
  `^~ prefix/` location per prefix. A prefix matches whole path segments, so
  `/storage` never captures `/storage-upload`.
- Development server blocks set `client_max_body_size 0`, so the backend
  enforces its own limits.
- `envkit dev init --replace` updates a development site in one config write
  and refuses to turn a plain site into a development one.

## Consequences

- Prefixes are limited to URL-safe characters and 16 entries, since they are
  written into nginx configuration.
- When the backend rejects a large upload without reading its body, nginx
  reports 502 instead of the backend's status.
