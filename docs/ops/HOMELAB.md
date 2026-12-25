# Homelab Guide

This guide covers planning a small Linux host for AutoDeploy and preparing it for a local source build. AutoDeploy is in an early development phase. The sizing ranges below are practical starting points, not measured requirements or performance guarantees. Application builds and workloads need additional resources beyond the control plane.

## Choose a host

| Host | Starting point | Notes |
| :--- | :--- | :--- |
| Mini PC or small x86-64 server | 2 CPU cores, 4 GB RAM, 32 GB SSD | A reasonable starting point for the control plane and light experiments. |
| Raspberry Pi or other ARM64 board | 4 GB RAM, 64-bit Linux, SSD storage | Prefer USB or NVMe SSD storage over a microSD card for database and build activity. Confirm Docker supports the board's OS and architecture. |
| Small VPS | 2 vCPU, 4 GB RAM, 40 GB disk | Suitable for initial evaluation. Check provider egress, storage, and backup options. |

Use more memory and disk for concurrent builds, large images, or hosted applications. Keep room for Docker image layers, build workspaces, logs, and database growth. These figures are planning guidance only; see [testing and benchmarks](../development/TESTING.md) for the project benchmark plan.

## Prepare Linux and Docker

Use a supported 64-bit Linux distribution, keep it updated, and install Docker Engine with BuildKit support. Follow the official installation instructions for your distribution at [docs.docker.com/engine/install](https://docs.docker.com/engine/install/).

Check the host before building:

```bash
uname -m
docker version
docker info
go version
```

The current source build requires Go 1.23 or newer. Docker Engine 24 or newer is the documented target. Enable BuildKit for commands that build images:

```bash
export DOCKER_BUILDKIT=1
```

Do not expose the Docker daemon over an unauthenticated TCP port. Membership in the Docker group grants broad host privileges, so use a dedicated account and restrict who can access it.

## Build and start the current control-plane skeleton

From a cloned repository:

```bash
go build -o autodeploy ./cmd/autodeploy
./autodeploy
```

The current binary validates configuration, writes a startup log, and waits for a shutdown signal. It does not yet host the dashboard or deploy applications. The documented default settings are listen address `:8080`, SQLite DSN `autodeploy.db`, work directory `/var/lib/autodeploy`, and log level `info`.

Configuration can be set with environment variables:

```bash
export AUTODEPLOY_LISTEN_ADDR=127.0.0.1:8080
export AUTODEPLOY_DB_DRIVER=sqlite
export AUTODEPLOY_DB_DSN=/var/lib/autodeploy/autodeploy.db
export AUTODEPLOY_WORK_DIR=/var/lib/autodeploy
export AUTODEPLOY_LOG_LEVEL=info
./autodeploy
```

The current executable does not create the work directory or database, so prepare any chosen paths yourself and ensure the service account can access them. Binding to `127.0.0.1` keeps the listener local. Do not expose the service directly to the internet.

## Local network, NAT, and remote access

For current evaluation, keep the process on a trusted LAN or access it over SSH. A tunnel, reverse proxy, HTTPS ingress, and NAT traversal are planned capabilities and are not implemented by this skeleton. Do not follow third-party tunnel instructions as if they were supported AutoDeploy setup.

When SSH server onboarding is implemented, use key-based authentication and verify the host key fingerprint. Do not put private keys, tokens, real credentials, or private IP addresses in tracked files or issue comments.

## Backups and updates

Stop the process before copying its SQLite file, and store backups somewhere separate from the host. Test that a backup can be restored. The current skeleton does not write application data or implement a backup command; database backup automation is planned.

For source updates, review the release notes, update the checkout, rebuild, and retain the previous binary until the new one starts successfully. See [the release process](RELEASE_PROCESS.md) for tag and artifact checks.
