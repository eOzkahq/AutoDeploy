# Local Development Setup

This guide covers setting up a local **AutoDeploy** development environment on Linux, macOS, or Windows (WSL2).

---

## Prerequisites

- **Go:** 1.23 or newer (`go version`)
- **Node.js & npm:** Node 20+ (for `web/` once Phase 2 UI is initialized)
- **Docker & BuildKit:** Docker Engine 24+ with BuildKit enabled
- **Git:** 2.40+

---

## Quick Start

```bash
# 1. Clone your fork
git clone https://github.com/<your-username>/AutoDeploy.git
cd AutoDeploy

# 2. Run Go checks & unit tests
go vet ./...
go test -race ./...

# 3. Build the control-plane binary
go build ./cmd/autodeploy
```

---

## Environment Variables (Local Dev)

- `AUTODEPLOY_LISTEN_ADDR` (default `:8080`)
- `AUTODEPLOY_DB_DRIVER` (`sqlite` default, or `postgres`)
- `AUTODEPLOY_DB_DSN` (default `autodeploy.db`)
- `AUTODEPLOY_WORK_DIR` (default `/var/lib/autodeploy`)
- `AUTODEPLOY_LOG_LEVEL` (`debug`, `info`, `warn`, `error`)
