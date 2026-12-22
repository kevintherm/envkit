# 0020 — Start the stack from the site

## Context

A PHP site previously had to repeat its PHP version in a startup group or manual start command. Applying the virtual host and making the hostname usable were separate operations.

## Decision

The site owns its PHP selector and optional managed service dependencies. Site startup uses the same service runner as startup groups and applies the web configuration after its dependencies start. A proxy site's upstreams remain under the developer's control.

## Consequences

Dependencies and the web server can be shared across sites, and a failed startup can be retried from the saved site. Hostname updates use the existing managed block. The operator can opt in to system CA trust from the same command, and privileged port forwarding remains machine configuration.

See [site startup](../services.md#serve-a-local-site) and its [implementation](../../core/usecase/site_up.go).
