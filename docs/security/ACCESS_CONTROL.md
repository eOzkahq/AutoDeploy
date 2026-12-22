# AutoDeploy - Access Control & MCP Permission Model

**Version:** 1.0  
**Related:** [Security Model](SECURITY_MODEL.md) | [STRIDE Threat Model](THREAT_MODEL.md)  

This document defines Role-Based Access Control (RBAC), API token scoping, and Model Context Protocol (MCP) authorization rules across AutoDeploy.

---

## 1. Authentication & Token Storage

- **Browser Sessions:** HTTP-only, `SameSite=Lax` cookies with CSRF protection on all mutating requests.
- **Passwords:** Hashed with **Argon2id**; login endpoints enforce rate limiting and constant-time comparison.
- **API & MCP Tokens:** Cryptographically random bearer tokens stored as **SHA-256 hashes** at rest, displayed once upon creation, and bound to explicit expiration and scopes.

---

## 2. RBAC Permission Matrix

| Capability | Viewer | Operator | Admin |
| :--- | :---: | :---: | :---: |
| View apps, servers, health, and deployment history | Yes | Yes | Yes |
| Search redacted runtime & build logs | Yes | Yes | Yes |
| Trigger deploy, restart, or manual rollback | No | Yes | Yes |
| Edit env vars & masked secrets | No | Yes | Yes |
| Onboard/remove servers, manage users, or rotate vault keys | No | No | Yes |
| Configure SSO, plugins, or platform upgrades | No | No | Yes |

---

## 3. Built-In MCP Server Authorization

```mermaid
flowchart LR
    Agent["AI Client (MCP)"] -->|"Bearer Token"| Auth["Token + RBAC Check"]
    Auth -->|"Default: Read-Only"| Read["list_apps, get_health, search_logs"]
    Auth -->|"Explicit Opt-In Scope"| Write["trigger_deploy, restart_app, rollback_app"]
    Write --> Audit["Immutable audit_events"]
```

- **Read-Only Default:** New MCP tokens grant read-only inspection tools only.
- **Scoped Writes:** Write tools (`trigger_deploy`, `restart_app`, `rollback_app`) require explicit opt-in scopes and respect the user's underlying RBAC role.
- **Redaction & Audit:** All MCP log outputs pass through secret redaction, and every MCP write records actor, token ID, and arguments in `audit_events`.
