# AutoDeploy - Module Boundaries & Package Contracts

**Version:** 1.0  
**Related:** [System Architecture](ARCHITECTURE.md)  

This document defines the package layout, responsibility boundaries, and allowed import directions for AutoDeploy's Go modular monolith.

---

## 1. Repository & Go Package Layout

```text
autodeploy/
├── cmd/
│   ├── autodeploy/          # Control-plane binary entrypoint (embeds web/dist)
│   ├── autodeploy-cli/      # Developer CLI binary (Phase 3)
│   └── autodeploy-agent/    # Optional lightweight node agent (Phase 4)
├── internal/
│   ├── domain/              # Shared domain structs, enums, typed errors (leaf)
│   ├── config/              # Typed YAML/env config loader & validator (leaf)
│   ├── security/            # Argon2id, sessions, API tokens, RBAC, AES-256-GCM vault, redaction
│   ├── store/               # SQLite (WAL) & PostgreSQL repositories + embedded migrations
│   ├── runtime/             # Docker, BuildKit, BuildAdapters, container lifecycle, isolation
│   ├── infra/               # ServerConnector (SSH / Agent), ProxyAdapter, SSL, TunnelProvider, DNS
│   ├── deployer/            # Deployment state machine, queue, durable runner, probes, rollback
│   ├── app/                 # Application registration, environments, service templates, logs
│   ├── api/                 # Versioned /api/v1 HTTP handlers, auth middleware, OpenAPI
│   ├── mcp/                 # Built-in MCP server (read-only default, scoped writes)
│   └── workflow/            # Event bus, cron triggers, workflow engine (Phase 6)
├── pkg/
│   ├── client/              # Generated Go API client SDK (Phase 3)
│   └── pluginsdk/           # Stable Plugin SDK interfaces (Phase 7)
├── web/                     # React + Vite + TypeScript dashboard (embedded via embed.FS)
└── website/                 # Public GitHub Pages site (reviews, feedback, enquiries)
```

---

## 2. Allowed Import Rules (No Circular Dependencies)

```mermaid
flowchart TB
    CMD["cmd/*"] --> API["internal/api & internal/mcp"]
    API --> APP["internal/app & internal/deployer"]
    APP --> INFRA["internal/infra & internal/runtime"]
    APP --> SEC["internal/security & internal/store"]
    INFRA --> SEC
    SEC --> DOM["internal/domain & internal/config"]
```

1. **Leaf Packages (`internal/domain`, `internal/config`):** Must not import any other `internal/*` package.
2. **Foundation Packages (`internal/security`, `internal/store`):** May import `domain` and `config`, but never `deployer`, `runtime`, `infra`, `app`, or `api`.
3. **Infrastructure & Runtime (`internal/infra`, `internal/runtime`):** May import `domain`, `config`, `security`, and `store`. Never import `api` or `app`.
4. **Core Orchestration (`internal/deployer`, `internal/app`):** Coordinates `runtime`, `infra`, `store`, and `security`. Never imports `api` or `mcp`.
5. **Interface Layer (`internal/api`, `internal/mcp`):** Thin transport adapters delegating all business logic to `app`, `deployer`, `infra`, and `security`.

---

## 3. Key Interface Contracts

| Interface | Defined In | Implementations |
| :--- | :--- | :--- |
| `ServerConnector` | `internal/infra` | `SSHConnector` (Phase 1), `AgentConnector` (Phase 4), `FakeConnector` (tests) |
| `BuildAdapter` | `internal/runtime` | `DockerfileAdapter` (Phase 1/3), `ComposeAdapter` (Phase 3), `BuildpackAdapter` (Phase 3) |
| `ProxyAdapter` | `internal/infra` | Caddy / Traefik reverse proxy adapter (Phase 2) |
| `TunnelProvider` | `internal/infra` | Optional `CloudflareTunnelAdapter` (Phase 2) |
| `DNSProvider` | `internal/infra` | Optional Cloudflare DNS / RFC2136 adapters (Phase 5) |
| `DatabaseEngine` | `internal/store` | PostgreSQL, MySQL, Redis provisioners (Phase 5) |

---

## 4. Testing Boundaries

- Every `internal/*` package must have unit tests using in-memory fakes for external dependencies.
- `internal/store` integration tests must pass against **both** SQLite and PostgreSQL.
- `internal/deployer` and `internal/runtime` E2E tests run against an isolated Docker daemon.
