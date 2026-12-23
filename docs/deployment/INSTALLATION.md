# Installation Guide

AutoDeploy is distributed as a single Go binary with embedded UI assets and SQLite (WAL mode) by default.

---

## Supported Environments

- **OS:** Linux (`amd64` and `arm64`), including Ubuntu, Debian, mini PCs, and Raspberry Pi-class nodes
- **Runtime:** Docker Engine 24+ with BuildKit enabled
- **Database:** SQLite (default, zero external daemon) or PostgreSQL (scale-out)

---

## Minimal Single-Node Setup

```bash
# Build from source
go build -o autodeploy ./cmd/autodeploy

# Run with defaults (SQLite at ./autodeploy.db, listening on :8080)
./autodeploy
```

*Note: Reproducible idle resource benchmarks (`sub-512 MB to 1 GB` target) will be published here upon Phase 1 completion.*
