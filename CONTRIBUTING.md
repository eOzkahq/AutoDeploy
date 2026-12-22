# Contributing to AutoDeploy

Thanks for helping build **AutoDeploy**. This page covers how to pick up work, run local checks, and what a pull request needs before it can be merged.

---

## Picking Up an Issue

- Comment on the issue first and wait to be assigned before you start.
- One assigned issue per person at a time.
- An assigned issue with no activity for 2 weeks may be reassigned.

---

## Before You Start

- Search open issues and pull requests first; someone may already be working on it.
- If two pull requests fix the same thing, the earlier one gets priority.
- Open an issue to discuss first before changing architecture, module boundaries (`docs/architecture/MODULES.md`), or dependencies.
- Check `docs/product/NON_GOALS.md` before proposing new features.

---

## Getting the Code

1. Fork the repository on GitHub, then clone your fork:

   ```bash
   git clone https://github.com/<your-username>/AutoDeploy.git
   cd AutoDeploy
   ```

2. Add the original repository as `upstream`:

   ```bash
   git remote add upstream https://github.com/eOzkahq/AutoDeploy.git
   ```

3. Create a branch from an up-to-date `main` using a clean prefix (`feat/`, `fix/`, `docs/`, `chore/`, `ci/`, `security/`, `test/`):

   ```bash
   git checkout main
   git pull upstream main
   git checkout -b feat/<short-description>
   ```

---

## Setup and Checks

Run the same checks that CI runs before pushing:

```bash
# Go control plane (Go 1.23+)
go vet ./...
go test -race ./...

# Frontend dashboard (once web/ is initialized)
cd web && npm ci && npm run build && npm test
```

For documentation changes, make sure relative links and Mermaid diagrams render cleanly and that Markdown files contain **no em dashes or mid dots**.

---

## Pull Requests

- Keep each pull request small and focused: **one issue per pull request**.
- Respect package dependency boundaries in `docs/architecture/MODULES.md`.
- Bug fixes need a regression test that fails without the fix.
- Never commit real secrets, private keys, tokens, or private server IP addresses.
- Use a **Conventional Commit** PR title, e.g. `feat(deployer): add TCP readiness probe`, `fix(infra): handle SSH timeout`, or `docs(ops): clarify homelab setup`.
- Put `Closes #N` or `Fixes #N` in the PR description so the issue closes automatically when merged.

---

## CI, eOzka Bot, and Review

- CI for first-time contributors may require a maintainer to approve the workflow run.
- **eOzka Bot (`eozka-bot[bot]`):**
  - Automatically triages your PR, checks formatting/security/diff risk, applies size/type labels, and posts a single updating review comment.
  - After pushing fixes, you can comment `/review` or `@eozka-bot review` to re-run the bot review.
- **eOzka CLA:** First-time contributors will be prompted to sign the [eOzka CLA](https://github.com/eOzkahq/.github/blob/main/CLA.md) by posting the signature phrase on the PR.
- **Waiting on Author:** When a maintainer is waiting for you to reply or push, they add the `waiting on author` label. After 14 days with no reply or push, the maintenance bot posts a reminder; after 30 days, the issue or pull request is closed. Replying or pushing stops the clock.

---

## AI-Assisted Contributions Policy

You may use AI coding assistants while contributing, provided that:

1. You understand and verify every line of code, test, and documentation you submit.
2. You disclose significant AI assistance in your pull request description.
3. You take full responsibility for correctness, security, and licensing.

Unreviewed, low-effort automated PR spam will be closed without merge.

---

## Licensing & Security

- **License:** By submitting a pull request, you agree that your contributions are licensed under the **Apache License 2.0** (`LICENSE`). DCO sign-off (`git commit -s`) is optional.
- **Security:** Never open a public GitHub issue for security vulnerabilities. Follow the private reporting process in [SECURITY.md](SECURITY.md).

---

## Community

- Use [GitHub Issues](https://github.com/eOzkahq/AutoDeploy/issues) for bugs and scoped tasks, and [GitHub Discussions](https://github.com/eOzkahq/AutoDeploy/discussions) for questions and homelab setups.
- Read our [Code of Conduct](CODE_OF_CONDUCT.md) and [Community Guide](docs/community/COMMUNITY.md).
