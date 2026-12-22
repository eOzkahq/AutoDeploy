# AutoDeploy - Security Model

**Version:** 1.0  
**Related:** [System Architecture](../architecture/ARCHITECTURE.md) | [Security Policy](../../SECURITY.md)  

This document establishes AutoDeploy's baseline security controls across build isolation, credential storage, remote server execution, log redaction, and AI/MCP authorization.

---

## 1. Core Security Principles

1. **Least Privilege:** Every user, API token, SSH key, plugin, and MCP client receives only the minimum permissions required.
2. **Build Isolation:** Application builds must never access control-plane secrets, the control-plane database, or unrestricted host filesystem paths.
3. **Secret Protection at Rest & in Flight:** Sensitive credentials are encrypted with AES-256-GCM before persistence and transmitted only over TLS/SSH/mTLS.
4. **Secret Redaction by Default:** Build logs, runtime logs, and error/request inspection streams pass through a redaction filter before storage or display.
5. **Auditable Mutations:** Security-sensitive operations (auth, RBAC changes, secret writes, deploys, rollbacks, MCP writes) emit immutable `audit_events`.

---

## 2. Build Isolation Boundary

```mermaid
flowchart LR
    CP["Control Plane + Secret Vault"] -. "Never Mounted" .-x Build["Ephemeral BuildKit Workspace"]
    Git["Pinned Commit SHA"] --> Build
    Build -->|"CPU / RAM / Disk Quotas + Timeout"| Image["Tagged OCI Image"]
    Image -->|"Runtime Env Secrets Only"| Container["Application Container"]
```

- Builds run inside ephemeral, resource-bounded workspaces with CPU, memory, disk, and execution-time limits.
- Mandatory workspace and build-container cleanup runs on success, failure, cancellation, and timeout.
- Runtime environment secrets are injected only when creating the application container, never during image building.

---

## 3. Remote Server & Agent Security

- **SSH-First Connectivity:** Key-based authentication only, with strict host-key fingerprint pinning during server onboarding (no blind `InsecureIgnoreHostKey`).
- **Optional Go Agent (Phase 4):** Outbound-first mTLS with short-lived single-use enrollment tokens, revocable client certificates, and allowlisted RPCs.

---

## 4. MCP & Extension Boundaries

- **Built-in MCP Server:** Read-only by default. Write operations (`deploy`, `restart`, `rollback`) require explicit opt-in token scoping and record full actor/parameter audit trails.
- **Plugins & Providers:** Extensions run under capability-based permission boundaries and cannot bypass platform RBAC or access ungranted secrets.
