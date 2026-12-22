# 0019: User-selected development hostnames

Status: Accepted (2026-12-22). Supersedes the `.test` restriction in [ADR 0015](0015-dev-workflow.md).

## Context

Development sites initially required a reserved testing suffix. Projects can also have an existing local hostname or use a development subdomain of a domain the user manages.

## Decision

Development sites and their Linux startup units use the same hostname syntax as other envkit sites. The user's name resolution and certificate trust determine whether the browser can open the site.

## Consequences

Examples continue to use the reserved `.test` suffix. Hostnames with other suffixes can use the same development and startup workflows.
