# Scope

The [supported module table](modules.md#supported-modules) lists the components selected for the Go rewrite. See [progress.md](progress.md) for implementation phases and verification.

The shared features in scope are service discovery and lifecycle, runtime and project profiles, virtual hosts and reverse proxying, local certificate authority and hosts entries, startup groups, Linux user-service startup, FlyEnv workspace and database import, an MCP server over the shared use cases, and the Vite and Go development workflow ([ADR 0015](decisions/0015-dev-workflow.md)).

## Out of scope

These weren't selected. Ask the user before porting any of them.
- Web server: tomcat.
- Languages and build tools: ruby, deno, bun, .NET, erlang, perl, zig, flutter, gradle.
- Data stores, caches and queues: neo4j, clickhouse, qdrant, memcached, rabbitmq.
- Search: elasticsearch, meilisearch, typesense, zincsearch.
- Service governance: consul, etcd, r-nacos, temporal.
- Developer tools: git, composer, dbgate, cron.
- AI: ollama, n8n, the AI coding CLIs, cliproxyapi/hermes/openclaw.
- Platform: the GUI, i18n, tray, auto-update and Windows.
