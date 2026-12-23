# Target Server Setup (SSH Onboarding)

This guide describes preparing a Linux VPS or homelab node to be managed by AutoDeploy over SSH.

---

## Prerequisites on Target Node

1. Linux host (`amd64` or `arm64`) with `systemd` and `openssh-server`.
2. Docker Engine installed with BuildKit enabled (`DOCKER_BUILDKIT=1`).
3. Dedicated non-root SSH key-based user (recommended) with Docker socket access.

---

## Security Notes

- Always use SSH key authentication (password auth disabled).
- AutoDeploy pins the target server's SSH host-key fingerprint during onboarding and rejects unexpected key changes.
- For nodes behind home NAT without a public IP, see `docs/deployment/HOMELAB.md` (optional Cloudflare Tunnel / outbound agent in Phase 4).
