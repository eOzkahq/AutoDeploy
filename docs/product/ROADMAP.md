# AutoDeploy - Development Roadmap (Phases 0 - 7)

Capability-based roadmap for 2026 - 2029. Dates represent planning estimates rather than rigid commitments.

```mermaid
flowchart LR
    P0["Phase 0: Foundation"] --> P1["Phase 1: Core Engine"]
    P1 --> P2["Phase 2: Hosting & UI"]
    P2 --> P3["Phase 3: CI/CD, CLI & MCP"]
    P3 --> P4["Phase 4: Multi-Server"]
    P4 --> P5["Phase 5: DBs & Backups"]
    P5 --> P6["Phase 6: Orchestration"]
    P6 --> P7["Phase 7: Maturity & GSoC"]
```

| Phase | Window | Key Outcome | Milestone |
| :--- | :--- | :--- | :--- |
| **Phase 0** | Dec 2026 - Mar 2027 | Engineering-ready repo, PDD v3.1, architecture, ADRs, security model, CI, governance, GitHub Pages | [Phase 0](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 1** | Apr 2027 - Jun 2027 | Local/SSH deployment engine, BuildKit isolation, durable runner, readiness probes, auto-rollback | [Phase 1](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 2** | Jul 2027 - Sep 2027 | Embedded React UI, Argon2id auth/RBAC, GitHub webhooks, reverse proxy, SSL, Tunnel, logs, review site | [Phase 2](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 3** | Oct 2027 - Dec 2027 | `/api/v1` + OpenAPI, CLI, GitLab/Bitbucket, pipelines, cache, PR previews, MCP server, detectors | [Phase 3](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 4** | Jan 2028 - Apr 2028 | Multi-server inventory, metrics, optional Go agent (mTLS), live log stream, NAT traversal, Provider SDK | [Phase 4](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 5** | May 2028 - Aug 2028 | Postgres/MySQL/Redis, volumes, S3 backups, snapshots, sleep/wake, preview DBs, DNS, homelab templates | [Phase 5](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 6** | Sep 2028 - Dec 2028 | Event workflows, blue-green, canary, auto-recovery, scheduler, scaling, clusters, optional K8s | [Phase 6](https://github.com/eOzkahq/AutoDeploy/milestones) |
| **Phase 7** | Jan 2029 - Mar 2029 | Error tracking, request inspection, OTel, SSO, CVE scan, Plugin SDK, GSoC 2029 readiness, `v1.0.0` | [Phase 7](https://github.com/eOzkahq/AutoDeploy/milestones) |
