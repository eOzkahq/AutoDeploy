# AutoDeploy - Core Deployment & Durable Runner Data Flows

**Version:** 1.0  
**Related:** [System Architecture](ARCHITECTURE.md) | [Module Boundaries](MODULES.md)  

This document details the end-to-end execution, readiness gating, disconnect reconciliation, and rollback data flows in AutoDeploy.

---

## 1. Deployment State Machine

Every deployment transitions strictly through persisted states in SQLite / PostgreSQL. Invalid transitions are rejected with typed domain errors and recorded in `audit_events`.

```mermaid
stateDiagram-v2
    [*] --> queued: Enqueue Commit SHA
    queued --> building: Acquire Per-App Lock
    building --> staging: BuildKit Image Tagged
    building --> failed: Build Error / Timeout
    staging --> verifying: Container Started
    verifying --> active: Readiness Probes Pass
    verifying --> rolling_back: Probes Fail / Timeout
    rolling_back --> rolled_back: Previous Release Restored
```

---

## 2. Readiness-Gated Rollout & Automatic Rollback

Traffic is never switched to a staged container until HTTP, TCP, or command readiness probes pass consecutive success thresholds after the configured startup grace period.

```mermaid
sequenceDiagram
    participant CP as Control Plane (Go)
    participant Node as Target Node (Docker + BuildKit)
    participant Proxy as Reverse Proxy / Tunnel
    participant Prev as Previous Healthy Container
    participant New as Staged Container

    CP->>Node: Start BuildKit in Isolated Workspace
    Node-->>CP: Image Built (autodeploy/app:rel-42)
    CP->>Node: Start Staged Container (Prev stays running)
    Node->>New: Poll Readiness Probe (HTTP / TCP / Cmd)
    alt Readiness Passes
        CP->>Proxy: Atomic Switch Upstream -> New
        CP->>Node: Keep Previous Release Image Preserved
        CP->>Node: Gracefully Stop Prev Container
    else Readiness Fails
        CP->>Node: Stop & Clean Up Unhealthy Staged Container
        Note over Prev,Proxy: Prev remains live with zero dropped requests
        CP->>CP: Record rolled_back + Failure Diagnostics
    end
```

---

## 3. Durable Server-Side Execution & SSH-Disconnect Reconciliation

Deployments execute via a detached runner on the target node that writes checkpoint state to disk. If SSH drops or the control plane restarts mid-deploy, AutoDeploy reconciles state upon reconnection without leaving orphan containers.

```mermaid
sequenceDiagram
    participant CP as Control Plane
    participant SSH as SSH Connector
    participant Runner as Detached Node Runner
    participant Disk as Node Checkpoint State

    CP->>SSH: Launch Detached Runner (deploy-id-99)
    SSH->>Runner: Start Build & Stage
    Runner->>Disk: Write checkpoint: building
    Note over CP,SSH: Temporary SSH Disconnect / Restart
    Runner->>Disk: Continue & write checkpoint: active
    CP->>SSH: Reconnect & Query Runner Checkpoint
    SSH-->>CP: Return checkpoint: active + container_id
    CP->>CP: Reconcile DB State & Sync Logs
```

---

## 4. Build Isolation & Secret Boundary

- **Build Time:** Ephemeral workspace with CPU/RAM/disk quotas, execution timeout, and mandatory cleanup on success, failure, or timeout. Control-plane secrets and runtime env secrets are **never** mounted into BuildKit.
- **Runtime:** Encrypted secrets from the AES-256-GCM vault are injected only when creating the application container, and all build/runtime logs pass through the secret redaction filter before persistence.
