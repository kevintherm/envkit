# Scope

These are the modules the user selected on 2026-12-21. The phase order is the build order. Status is tracked only in [progress.md](progress.md).

| Phase | Module | Kind | Notes |
|---|---|---|---|
| P0 | core: domain, boundary, config, paths, proc, discover, online, CLI skeleton, wiring | — | prerequisite |
| P1 | nginx | Service | the user's current stack |
| P1 | php (CLI + FPM) | Runtime + Service | multiple FPM versions at once |
| P1 | mysql | Service | |
| P1 | postgresql | Service | |
| P1 | redis | Service | |
| P1 | sites / vhosts | — | nginx renderer first; import from FlyEnv |
| P1 | hosts file | — | managed block, sudo |
| P1 | local CA / SSL | — | pure Go x509 |
| P1 | startup groups | — | named, ordered sets of instances |
| P2 | apache | Service | VhostRenderer |
| P2 | caddy | Service | VhostRenderer |
| P2 | frankenphp | Service | VhostRenderer |
| P2 | http serve | Service | native Go `net/http`, no external binary |
| P3 | node | Runtime | |
| P3 | go | Runtime | |
| P3 | java | Runtime | |
| P3 | rust | Runtime | |
| P3 | swoole-cli | Runtime | |
| P3 | roadrunner | Service | per-project `.rr.yaml` |
| P4 | mkcert | Tool | |
| P4 | dns server | Service | native Go |
| P4 | numa | Service | |
| P4 | cloudflared | Tool | |
| P4 | cloudflare tunnel | Service | needs the user's API token |
| P5 | mailpit | Service | |
| P5 | pure-ftpd | Service | |
| P5 | ftp-srv | Service | native Go |
| P5 | minio | Service | |
| P5 | rustfs | Service | |
| P6 | podman | Tool | machines, containers and images (no compose) |
| P6 | MCP server | delivery adapter | `apps/envkit/internal/mcp`, over the same use cases |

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
