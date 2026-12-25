# Troubleshooting

This page covers checks for the current Go control-plane skeleton and common host-level problems relevant to the planned deployment engine. The current executable only validates configuration, logs startup, and waits for a signal. Docker builds, readiness probes, SSH onboarding, and application logs are not implemented yet.

## Capture basic context

Run these commands from the repository checkout and include their output when opening a non-security bug report. Redact usernames, hostnames, private addresses, and other sensitive values first.

```bash
go version
go env GOOS GOARCH
docker version
docker info
git status --short
```

Never attach credentials, private keys, unredacted environment dumps, or secret-bearing logs. Report security vulnerabilities using the private process in [SECURITY.md](../../SECURITY.md), not a public issue.

## Build or startup problems

### `go` is not found or the version is too old

Install Go 1.23 or newer, open a new shell, and verify with `go version`. Then retry:

```bash
go build ./cmd/autodeploy
```

### Configuration validation fails

The current config loader reads `AUTODEPLOY_LISTEN_ADDR`, `AUTODEPLOY_DB_DRIVER`, `AUTODEPLOY_DB_DSN`, `AUTODEPLOY_WORK_DIR`, and `AUTODEPLOY_LOG_LEVEL`. Valid database drivers are `sqlite` and `postgres`; valid log levels are `debug`, `info`, `warn`, and `error`. Empty listen address, DSN, or work directory is rejected.

Inspect only the relevant variable names and avoid printing values that may contain credentials. To return to defaults, unset the override variables in your shell and start the binary again.

### Port is already in use

Choose another local address, for example `127.0.0.1:18080`, or stop the process that owns the port. On Linux, identify the listener with:

```bash
ss -ltnp
```

The current skeleton does not open an HTTP listener yet, so a successful startup log does not prove that an API or dashboard is available.

### Permission denied for the work directory or database path

The current program validates these paths but does not create or open them. Create the directory and assign access to the account that runs AutoDeploy:

```bash
sudo install -d -o "$USER" -g "$USER" /var/lib/autodeploy
```

If running under a dedicated service account, replace `$USER` with that account and group. Avoid making the directory world-writable.

## Docker and BuildKit

The current control-plane skeleton does not contact Docker. If preparing a host for future build features, check that Docker is running and that the account has appropriate access:

```bash
docker version
docker info
DOCKER_BUILDKIT=1 docker build -t local-check .
```

Use a real project Dockerfile for the build check. If the daemon is unreachable, start or repair the Docker service using your distribution's instructions. Do not expose the daemon on an unauthenticated network socket. Access through the Docker group is effectively privileged host access.

## SQLite and lock contention

SQLite is the documented default, but the current skeleton does not open a database. For future database lock errors, first confirm only one process is using the same database file. Check free disk space and filesystem permissions, then stop writers cleanly before copying or restoring the database. Do not delete journal or WAL files while the database is active. Preserve a copy before attempting recovery.

## SSH, readiness, and log inspection

SSH host-key mismatch diagnostics, readiness probe timeouts, and application log inspection will be documented when those features are implemented. For now, check ordinary SSH connectivity independently with your system's SSH client and verify the server fingerprint out of band. Never bypass host-key checking to silence a mismatch.
