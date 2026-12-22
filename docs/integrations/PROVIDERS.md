# AutoDeploy - Infrastructure & Service Provider Contracts

**Version:** 1.0  
**Related:** [System Architecture](../architecture/ARCHITECTURE.md) | [Module Boundaries](../architecture/MODULES.md)  

AutoDeploy decouples core deployment workflows from external cloud, DNS, tunnel, and storage vendors using standardized Go interfaces.

---

## 1. Provider Categories

```mermaid
flowchart LR
    Core["AutoDeploy Core"] --> Tunnel["TunnelProvider (Cloudflare Optional)"]
    Core --> DNS["DNSProvider (Cloudflare / RFC2136)"]
    Core --> Cloud["CloudProvider (VPS SDK)"]
    Core --> Storage["ObjectStorageProvider (S3 / R2 / MinIO)"]
```

- **TunnelProvider:** Optional zero-config ingress for NAT-restricted homelabs (e.g., Cloudflare Tunnel). Core AutoDeploy runs normally with zero tunnel providers configured.
- **DNSProvider:** Optional automated `A`/`AAAA`/`CNAME` record sync with dry-run support and zero side effects on unrelated records.
- **CloudProvider:** Standardized VPS provisioning (`ProvisionServer`, `DestroyServer`, `ListRegions`, `GetStatus`) for Phase 4.
- **ObjectStorageProvider:** S3-compatible off-site backup upload/download (`Put`, `Get`, `Delete`, `List`) for Phase 5.

---

## 2. Conformance & Security Rules

1. Every provider adapter must pass its shared interface conformance test suite against a local mock or container (e.g., MinIO, PowerDNS).
2. Provider API keys and tokens must be stored exclusively in the AES-256-GCM secret vault and masked in all API/UI responses.
3. No provider adapter may become a mandatory runtime dependency for single-node self-hosting.
