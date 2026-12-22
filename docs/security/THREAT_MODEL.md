# AutoDeploy - STRIDE Threat Model

**Version:** 1.0  
**Related:** [Security Model](SECURITY_MODEL.md) | [System Architecture](../architecture/ARCHITECTURE.md)  

This document evaluates threats across AutoDeploy's control plane, BuildKit runners, SSH/agent channels, webhooks, and built-in MCP server using the **STRIDE** methodology.

---

## 1. Trust Boundaries

```mermaid
flowchart LR
    Ext["External: Git Webhooks / Browser / MCP"] -->|"Boundary 1: Auth + HMAC + RBAC"| CP["Control Plane (Go)"]
    CP -->|"Boundary 2: SSH Pinning / mTLS Agent"| Node["Target Linux Node"]
    Node -->|"Boundary 3: Ephemeral Build Sandbox"| Build["BuildKit Workspace"]
```

---

## 2. STRIDE Threat Matrix

| Category | Threat | Affected Boundary | Mitigation | Verification |
| :--- | :--- | :--- | :--- | :--- |
| **Spoofing** | Forged GitHub/GitLab webhook triggers fake deploy | Boundary 1 | Mandatory HMAC-SHA256 / token verification + constant-time compare | Webhook `401` unit & integration tests |
| **Spoofing** | MITM on target Linux server over SSH | Boundary 2 | Strict SSH host-key fingerprint pinning during onboarding | Reject unknown host keys in tests |
| **Tampering** | Malicious Dockerfile escapes build context or reads control-plane DB | Boundary 3 | Ephemeral workspace, path-traversal checks, no control-plane mounts | Symlink escape & isolation tests |
| **Repudiation** | Unattributed secret change, deploy, or MCP write action | Boundary 1 | Immutable `audit_events` logging actor, token ID, and timestamp | Audit log assertions on all mutations |
| **Information Disclosure** | Runtime env secrets or SSH keys leak into build/app logs | Boundary 1 & 3 | Secret redaction filter + AES-256-GCM vault + runtime-only injection | Secret-masking regression test suite |
| **Denial of Service** | Runaway BuildKit build exhausts homelab CPU, RAM, or disk | Boundary 3 | CPU/RAM quotas, build timeouts, log rotation, mandatory cleanup | Timeout & cleanup integration tests |
| **Elevation of Privilege** | AI agent via MCP triggers unauthorized production deploy | Boundary 1 | MCP read-only by default; scoped opt-in write tokens + RBAC | MCP negative authorization tests |

---

## 3. Residual Risk & Review Cadence

- Every new external integration (Tunnel, DNS, Cloud Provider, Plugin) must update this threat model before merging.
- Security-sensitive bugs are handled privately per `SECURITY.md`.
