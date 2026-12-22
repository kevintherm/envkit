# 0018: Shared reverse proxy routes

Status: Accepted (2026-12-22). Extends the nginx-specific rendering in [ADR 0015](0015-dev-workflow.md) and [ADR 0016](0016-dev-backend-paths.md).

## Context

Plain sites need to send paths to local applications. Development sites need the same routing semantics across the supported web servers.

## Decision

Give each site a shared set of validated path-to-origin routes. A development site derives its routes from its backend prefixes and its frontend port. The nginx, Apache and Caddyfile renderers keep the request path, preserve the segment boundary, and forward WebSocket upgrades. FrankenPHP shares the Caddyfile renderer.

## Consequences

This model accepts HTTP upstream origins and has consistent matching across servers. TLS terminates at the site. A target URL with its own path, a custom nginx rewrite or a non-HTTP origin needs review during import.
