# Contributing to AutoDeploy

Thank you for contributing to **AutoDeploy**! We welcome bug reports, documentation improvements, one-click service templates, and code contributions from the community.

---

## 1. Claim an Issue First (Comment-to-Assign)

To prevent duplicate work and wasted effort:

1. Browse [open issues](https://github.com/eOzkahq/AutoDeploy/issues) (start with `good first issue` or `help wanted`).
2. **Comment on the issue** asking to be assigned (for example: *"I would like to work on this issue"*).
3. Wait for a maintainer (`@anveshna25`, `@Inkesk-Dozing`, or `@Kush05Bhardwaj`) to assign the issue to you before opening a Pull Request.
4. Keep each PR focused on **1 atomic issue = 1 PR**.

---

## 2. Fork, Branch & Protected `main` Rules

Direct pushes, force pushes, and deletions on `main` are blocked by branch protection. All changes must arrive via a Pull Request:

1. **Fork** `eOzkahq/AutoDeploy` to your GitHub account.
2. **Create a branch** from `main` using a clean Conventional prefix:
   - `feat/<short-slug>`
   - `fix/<short-slug>`
   - `docs/<short-slug>`
   - `chore/<short-slug>`
   - `ci/<short-slug>`
   - `security/<short-slug>`
3. Keep PR titles in **Conventional Commits** format: `<type>(<scope>): <summary>`.
4. Link your PR to the assigned issue using `Closes #<issue-number>`.

---

## 3. Licensing (Apache License 2.0)

- **License:** AutoDeploy is licensed under the **Apache License 2.0** (`LICENSE`).
- By submitting a Pull Request, you agree that your contributions are licensed under the Apache License 2.0.
- DCO sign-off (`git commit -s`) is optional and not required to merge.

---

## 4. Quality & Testing Standards

- Follow the module boundaries in `docs/architecture/MODULES.md`.
- Add unit tests (and dual-DB / E2E tests where applicable) for code changes.
- Never commit real credentials, private keys, tokens, or private server IP addresses.
- Keep documentation clear, accurate, and free of em dashes or mid dots.

---

## 5. AI-Assisted Contributions Policy

You may use AI coding assistants while contributing, provided that:

1. **You understand and verify** every line of code, test, and documentation you submit.
2. **You disclose** significant AI assistance in your PR description.
3. **You take full responsibility** for correctness, security, licensing, and DCO compliance.

Unreviewed, low-effort automated PR spam will be closed without merge.

---

## 6. Security Reports

Never open a public GitHub issue for security vulnerabilities. Follow the private disclosure process in `SECURITY.md`.
