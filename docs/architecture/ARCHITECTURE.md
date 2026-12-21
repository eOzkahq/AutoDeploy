# AutoDeploy - System Architecture

**Version:** 1.0  
**Status:** Baseline Architecture (Phase 0)  
**Architectural Style:** 5-Layer Modular Monolith in Go  

---

## 1. Architectural Philosophy

AutoDeploy is designed as a **modular monolith** compiled into a single Go binary with embedded React + Vite static assets.

Starting as a modular monolith avoids the operational and memory overhead of distributed microservices (message brokers, service meshes, multi-process orchestration) on constrained VPS and homelab hardware, while preserving strict internal package boundaries so individual components can be extracted later if scale demands it.

```mermaid
flowchart TB
    subgraph DX["Developer Interface Layer"]
        UI["Embedded React + Vite UI"]
        CLI["autodeploy CLI"]
        API["/api/v1 REST API"]
        MCP["Built-in MCP Server"]
    end

    subgraph Core["Core Application Layer"]
        App["Application Lifecycle"]
        Deploy["Deployment Engine & Runner"]
        Build["Build Orchestrator"]
        Workflow["Workflow & Scheduler"]
    end

    subgraph Infra["Infrastructure Layer"]
        SSH["SSH Connector"]
        Agent["Optional Go Agent (mTLS)"]
        Proxy["Reverse Proxy & SSL"]
        Tunnel["Optional Tunnel Adapter"]
    end

    subgraph Found["Platform Foundation Layer"]
        Auth["Auth, Sessions & RBAC"]
        Vault["AES-256-GCM Secret Vault"]
        Store["SQLite (WAL) / PostgreSQL"]
        Audit["Structured Logs & Audit"]
    end

    subgraph Ext["Extension Layer"]
        Providers["Provider SDK (Cloud, DNS, S3)"]
        Plugins["Plugin SDK & Sandbox"]
        Templates["Service Templates"]
    end

    DX --> Core
    Core --> Infra
    Core --> Found
    Infra --> Found
    Ext --> Core
    Ext --> Infra
```

---

## 2. Dependency Direction Rules

To keep the codebase maintainable and testable:

1. **Top-Down Dependencies Only:** `Developer Interface` -> `Core Application` -> `Infrastructure` -> `Platform Foundation`.
2. **No Circular Imports:** Sibling packages inside `internal/` communicate via Go interfaces defined by the consumer or shared domain types in `internal/domain`.
3. **Foundation Is Leaf-Level:** `internal/store`, `internal/security`, and `internal/config` never import `internal/deployer` or `internal/api`.
4. **External Integrations Behind Interfaces:** Docker/BuildKit, SSH, Agent, Reverse Proxy, Cloudflare Tunnel, DNS, and S3 live behind explicit Go interfaces so unit tests can run with fast in-memory fakes.

---

## 3. Control-Plane & Target-Node Topology

AutoDeploy separates the **Control Plane** (state, API, UI, scheduler) from **Target Nodes** (where builds and containers run). On single-node installs, both reside on the same Linux host.

```mermaid
sequenceDiagram
    participant Dev as Developer / Webhook
    participant CP as Control Plane (Go)
    participant DB as SQLite / PostgreSQL
    participant Node as Target Node (SSH / Agent)

    Dev->>CP: Trigger Deployment (Commit SHA)
    CP->>DB: Persist state = queued -> building
    CP->>Node: Start Detached Runner (BuildKit + Isolation)
    Node-->>CP: Checkpoint state = staging
    Node->>Node: Run Readiness Probes (HTTP / TCP / Cmd)
    alt Probes Pass
        Node->>Node: Switch Proxy Traffic & Preserve Prev Release
        CP->>DB: Update state = active
    else Probes Fail
        Node->>Node: Auto-Rollback to Previous Release
        CP->>DB: Update state = rolled_back
    end
```

---

## 4. Durable Server-Side Execution

Deployments must not fail if an SSH session drops or the browser tab closes:

- Every deployment is tracked in the database (`queued -> building -> staging -> verifying -> active | failed | rolled_back`).
- Target-node execution runs via a detached server-side runner that checkpoints progress to local state on the node.
- Upon SSH reconnect or control-plane restart, the control plane reconciles in-flight runner state cleanly without leaving orphan containers.

---

## 5. Minimal Footprint & Homelab Constraints

- **Default Persistence:** SQLite with WAL mode enabled requires zero external DB daemon.
- **Scale-Out Persistence:** PostgreSQL is supported behind the same repository interface and tested in CI parity.
- **Zero Mandatory Cloud Dependencies:** Cloudflare Tunnel, cloud providers, and OTLP tracing are strictly optional adapters.
