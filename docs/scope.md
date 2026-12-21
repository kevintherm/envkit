# Scope

The [supported module table](modules.md#supported-modules) lists the components selected for the Go rewrite. See [progress.md](progress.md) for implementation phases and verification.

The shared features in scope are service discovery and lifecycle, runtime selection, virtual hosts and FlyEnv site import, managed hosts entries, local certificate authority, startup groups, MySQL and PostgreSQL import, an MCP server over the same use cases, and the Vite and Go development workflow added at the user's request ([ADR 0015](decisions/0015-dev-workflow.md)).

## Out of scope

These weren't selected. Ask the user before porting any of them.
- Web server: tomcat.
- Languages and build tools: python, ruby, deno, bun, .NET, erlang, perl, zig, flutter, gradle.
- Data stores, caches and queues: mariadb, mongodb, neo4j, clickhouse, qdrant, memcached, rabbitmq.
- Search: elasticsearch, meilisearch, typesense, zincsearch.
- Service governance: consul, etcd, r-nacos, temporal.
- Developer tools: git, composer, dbgate, cron.
- AI: ollama, n8n, the AI coding CLIs, cliproxyapi/hermes/openclaw.
- Platform: the GUI, i18n, tray, auto-update and Windows.
