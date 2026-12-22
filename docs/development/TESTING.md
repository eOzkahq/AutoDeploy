# AutoDeploy - Testing Strategy & Resource Budgets

**Version:** 1.0  
**Related:** [Module Boundaries](../architecture/MODULES.md) | [Database Architecture](../architecture/DATABASE.md)  

This document defines AutoDeploy's automated testing tiers and reproducible resource-footprint benchmark methodology.

---

## 1. Testing Pyramid

```mermaid
flowchart LR
    Unit["Tier 1: Unit Tests (go test -race + Vitest)"] --> Int["Tier 2: Dual-DB Integration (SQLite + Postgres)"]
    Int --> E2E["Tier 3: Docker E2E (BuildKit, Readiness, Rollback)"]
    E2E --> Bench["Tier 4: Idle Footprint Benchmark"]
```

- **Tier 1 (Unit Tests):** Fast, deterministic tests using in-memory fakes for `ServerConnector`, `ProxyAdapter`, and `BuildAdapter`. Must pass under `go test -race ./...`.
- **Tier 2 (Dual-DB Integration):** All `internal/store` repository and migration tests execute against **both** SQLite (WAL mode) and PostgreSQL in CI.
- **Tier 3 (Docker E2E & Fault Recovery):** Exercises real Docker/BuildKit builds, readiness probes, automatic rollback on broken releases, and SSH-disconnect state reconciliation.
- **Tier 4 (Security Regression):** Verifies secret redaction in logs/API, build isolation (no host/vault access), HMAC webhook rejection (`401`), and RBAC/MCP boundaries.

---

## 2. Minimal Footprint Benchmark Plan

AutoDeploy targets a **sub-512 MB to 1 GB idle RAM** footprint for the minimal single-node profile. This is an **engineering goal validated through benchmarks**, not an unverified guarantee.

### Benchmark Methodology

1. Provision a clean Linux VM / mini PC node (`1-2 vCPU`, `1-2 GB RAM`) with SQLite default.
2. Start the minimal `autodeploy` systemd profile with 0 active deploys and 1 idle sample app.
3. Measure RSS memory, idle CPU %, and disk footprint over a 15-minute window using `/proc/<pid>/status` and `docker stats`.
4. Publish reproducible benchmark scripts and results in `docs/deployment/INSTALLATION.md` at Phase 1 and Phase 7 milestones.
