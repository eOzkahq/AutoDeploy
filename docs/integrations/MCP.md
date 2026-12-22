# AutoDeploy - Built-In MCP Server Specification

**Version:** 1.0  
**Related:** [Access Control](../security/ACCESS_CONTROL.md) | [Module Boundaries](../architecture/MODULES.md)  

AutoDeploy includes a built-in **Model Context Protocol (MCP)** server so compatible AI coding tools can inspect infrastructure and trigger explicitly authorized actions using the same RBAC and audit model as the dashboard and CLI.

---

## 1. Security & Authorization Rules

```mermaid
flowchart LR
    Client["AI Client (MCP)"] -->|"Bearer Token"| Auth["Token + RBAC Middleware"]
    Auth -->|"Default: Read-Only"| Read["Inspection Tools"]
    Auth -->|"Explicit Opt-In Scope"| Write["Scoped Write Tools"]
    Write --> Audit["Immutable audit_events"]
```

- **Read-Only Default:** Newly issued MCP tokens only permit read-only inspection tools.
- **Scoped Writes:** Write operations require explicit opt-in token scopes and respect the user's underlying RBAC role (`Operator` or `Admin`).
- **Secret Redaction:** All log and config outputs pass through the secret redaction filter before returning to MCP clients. Never expose plaintext env secrets, DB passwords, or SSH private keys.
- **Mandatory Audit Trail:** Every MCP write invocation records actor, token ID, tool name, and sanitized arguments in `audit_events`.

---

## 2. Tool Surface

### Read-Only Tools (Default)
- `list_apps` - List registered applications and environments.
- `get_app_health` - Retrieve container/readiness health and uptime status.
- `get_deploy_history` - Inspect recent deployments, commit SHAs, and rollback candidates.
- `search_logs` - Query redacted runtime and build logs by time range or keyword.
- `list_servers` - Inspect connected servers, connectivity status, and resource metrics.

### Scoped Write Tools (Opt-In Only)
- `trigger_deploy` - Enqueue a deployment for an authorized application environment.
- `restart_app` - Restart an application's active container.
- `rollback_app` - Roll back to a preserved healthy release.
