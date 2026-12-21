# AutoDeploy - Master Product Definition Document (PDD)

**Organization:** eOzka  
**Product:** AutoDeploy  
**Document Version:** 3.1  
**Document Status:** Product Scope Baseline  
**Product Category:** Open-Source Application Deployment & Infrastructure Management Platform  
**Project Direction:** Open-Source First  
**Proposed License:** Apache License 2.0 (DCO Required)

---

## 1. Executive Summary

AutoDeploy is an open-source application deployment, hosting, and infrastructure management platform designed to simplify how developers build, deploy, operate, monitor, and manage applications across cloud servers, VPS environments, dedicated machines, and homelab infrastructure.

Instead of stitching together separate tools for Git webhooks, builds, Docker, reverse proxies, SSL, databases, logs, monitoring, and backups, AutoDeploy unifies these workflows into a lightweight Go modular monolith with an embedded React + Vite dashboard.

Core functionality remains freely self-hostable under Apache License 2.0 without artificial feature restrictions. Alongside the core platform, AutoDeploy maintains a public GitHub Pages website for user reviews, ratings, testimonials, structured feedback, and optional related-service enquiries.

---

## 2. Vision, Mission & Core Principles

- **Vision:** Make application deployment and infrastructure management accessible, transparent, and manageable regardless of infrastructure size.
- **Mission:** Reduce operational complexity from source code to production while preserving complete user ownership over servers and data.
- **Core Principles:** Open Source First, Self-Hosting Freedom, Simplicity Without Limitation, Lightweight Architecture, Infrastructure Independence, Security by Design, Community Driven, Extensibility, Reliability, and No Artificial Feature Restrictions.

---

## 3. Target Audiences & Homelab Strategy

AutoDeploy serves solo developers, homelab enthusiasts and self-hosters (mini PCs, Intel NUC, Raspberry Pi, local Linux, NAS), freelancers/agencies, startups, open-source maintainers, and enterprise teams. Homelabbing and NAT-restricted environments are first-class use cases, supported by optional Cloudflare Tunnel ingress and minimal installation profiles.

---

## 4. Thirteen Functional Domains

1. **Application Management:** Registration, env separation (dev/staging/prod), lifecycle controls, resource allocation, import/export.
2. **Deployment Engine:** Git SHA pinning, Dockerfile/BuildKit builds, FIFO queue, detached durable runner, HTTP/TCP/command readiness probes, release preservation, automatic/manual rollback, blue-green, canary.
3. **Source Control & CI/CD:** GitHub, GitLab, Bitbucket, signed webhooks, multi-stage pipelines, build cache, artifacts, PR previews, approvals, pluggable build adapters.
4. **Runtime & Containers:** Docker + BuildKit isolation, container lifecycle, image pruning, persistent volumes, optional Kubernetes adapter.
5. **Infrastructure & Servers:** SSH-first onboarding with strict host-key pinning, capability probes, multi-server inventory, optional lightweight Go agent (mTLS), NAT traversal, Infrastructure Provider SDK.
6. **Domains, Networking & Ingress:** Custom domains, reverse proxy routing, automated ACME SSL, optional Cloudflare Tunnel, DNS automation, private overlay networking.
7. **Database & Storage:** PostgreSQL, MySQL, Redis provisioning, persistent volumes, scheduled/S3 backups, verified restore, snapshots, cloning, sleep/wake schedules, preview DBs, branching.
8. **Monitoring & Observability:** Health/uptime checks, server metrics, native structured JSON logs with secret redaction, alerts, native error tracking, PII-redacted request inspection, OpenTelemetry tracing.
9. **Security & Access:** Argon2id auth, HTTP-only sessions, scoped API tokens, RBAC, AES-256-GCM secret vault, build isolation, CVE scanning, SSO (OIDC/SAML), audit trails.
10. **Automation & Orchestration:** Internal event bus, event/cron workflows, automated failure recovery policies, resource-aware scheduler, horizontal scaling, cluster foundations.
11. **Developer Experience & MCP:** Embedded React + Vite UI, `autodeploy` CLI, `/api/v1` REST API + OpenAPI 3.1, Go/TS SDKs, built-in MCP server (read-only default, scoped writes with audit).
12. **Plugin & Integration Ecosystem:** Standardized provider contracts, Plugin SDK, permission sandbox, developer guides.
13. **Platform Administration:** First-run setup, user/role admin, background jobs, safe self-upgrades, minimal Linux installer, idle benchmarks.

---

## 5. Technical Baseline & Governance

- **Control Plane:** Go modular monolith (`SQLite` default with WAL mode, `PostgreSQL` scale-out).
- **Dashboard:** React + Vite embedded via `embed.FS`.
- **Server Comms:** SSH-first with detached durable runner; optional Go agent (mTLS) in Phase 4.
- **Governance:** Company-led open source by eOzka under Apache License 2.0 + Developer Certificate of Origin (DCO), with a parallel 2027-2029 organizational track toward GSoC 2029 readiness.
