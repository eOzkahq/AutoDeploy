# Coding Standards & Conventions

All contributions to **AutoDeploy** follow these conventions to keep the modular monolith readable, safe, and easy to review.

---

## Go Conventions

1. **Package Boundaries:** Follow `docs/architecture/MODULES.md`. Never introduce circular imports between `internal/` packages.
2. **Formatting & Linting:** Run `gofmt`, `go vet ./...`, and `go test -race ./...` before pushing.
3. **Error Handling:** Wrap errors with context (`fmt.Errorf("deployer: stage %s: %w", id, err)`) and avoid swallowing errors silently.
4. **No Secret Leaks:** Never log credentials, tokens, or SSH private keys; route logs through the redaction logger.
5. **Interfaces at Consumer Boundaries:** Keep external integrations (SSH, Docker, Proxy, Tunnel, DNS, DB) behind small Go interfaces with in-memory fakes for unit tests.

---

## TypeScript / React Conventions (`web/`)

- Strict TypeScript (`tsc --noEmit` clean).
- Accessible semantic HTML and keyboard navigation.

---

## Git & Documentation

- Use **Conventional Commits** for PR titles (`feat(scope): ...`, `fix(scope): ...`, `docs(scope): ...`).
- Keep Markdown free of em dashes and mid dots, and verify all Mermaid diagrams and relative links.
