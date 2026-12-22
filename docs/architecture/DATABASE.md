# AutoDeploy - Database Architecture & Dual-Engine Strategy

**Version:** 1.0  
**Related:** [System Architecture](ARCHITECTURE.md) | [Module Boundaries](MODULES.md)  

AutoDeploy uses **SQLite** as its zero-dependency default database for single-node and homelab installs, and supports **PostgreSQL** for larger or scale-out deployments behind the same `internal/store` repository interfaces.

---

## 1. Dual-Engine Parity Architecture

```mermaid
flowchart LR
    App["internal/app & internal/deployer"] --> Repo["internal/store Interfaces"]
    Repo --> SQLite["SQLite Driver (WAL + FK + Busy Timeout)"]
    Repo --> PG["PostgreSQL Driver (pgx Pool)"]
    SQLMig["Embedded Versioned SQL Migrations"] --> SQLite
    SQLMig --> PG
```

---

## 2. SQLite Configuration (Single-Node Default)

To avoid `SQLITE_BUSY` errors under concurrent background workers and HTTP requests:

- Enable **WAL mode** (`PRAGMA journal_mode = WAL;`).
- Enable **foreign keys** (`PRAGMA foreign_keys = ON;`).
- Set **busy timeout** (`PRAGMA busy_timeout = 5000;`).
- Serialize write transactions where appropriate and keep transactions short (never hold a DB transaction open across SSH or Docker network calls).

---

## 3. Versioned Migrations & CI Parity

- Migrations live as numbered, embedded SQL files (`0001_initial_schema.sql`, etc.) tracked in a `schema_migrations` table.
- All schema changes must apply cleanly to **both** SQLite and PostgreSQL.
- Every PR touching `internal/store` must pass the dual-engine CI integration matrix (`sqlite` + `postgres`).

---

## 4. Safe Backups & Snapshots

- SQLite backups must use online backup APIs or `VACUUM INTO` rather than raw file copy while WAL writes are active.
- Control-plane upgrades automatically snapshot the database and dry-run pending migrations before switching binaries.
