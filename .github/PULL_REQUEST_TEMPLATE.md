## Summary of Changes

Describe what this PR implements and why. Keep each PR focused on a single atomic issue.

**Linked Issue:** Closes #

## Architecture Flow

```mermaid
flowchart LR
    Trigger["Caller / Trigger"] --> Component["Modified Component"]
    Component --> Verification["Tests & Audit"]
```

## Technical Implementation

- ...
- ...

## Verification & Testing

- [ ] Unit tests added/updated and passing (`go test ./...` / `npm test`)
- [ ] Dual-DB / E2E integration tests verified (if applicable)
- [ ] Documentation updated (`docs/` or `README.md`)

## Open-Source Checklist

- [ ] PR title follows Conventional Commits (`feat(...)`, `fix(...)`, `docs(...)`, `chore(...)`, `ci(...)`, `security(...)`)
- [ ] Branch name uses clean prefix (`feat/`, `docs/`, `chore/`, `ci/`, `security/`, `fix/`)
- [ ] No real secrets, credentials, or private server IPs included
