# AutoDeploy - Non-Goals & Product Boundaries

To prevent uncontrolled scope expansion and preserve a lightweight, dependable core, AutoDeploy explicitly avoids the following:

## Initial Non-Goals

- Building a hyperscale cloud provider or operating a global data-center network.
- Replacing AWS, Azure, Google Cloud, Docker, or Git.
- Requiring Kubernetes for basic application deployment.
- Building a general-purpose source-code hosting platform.
- Developing a proprietary programming language or container runtime.
- Introducing microservices before measurable operational or scale requirements justify them.
- Granting AI agents (via MCP) unrestricted, un-audited direct infrastructure privileges.
- Supporting every cloud/DNS provider from the first release instead of standardized adapters.
- Making a hosted cloud control plane a prerequisite for self-hosting.
- Restricting essential deployment, server, or backup functionality to paid tiers.
- Turning the public product review website into a code-review or contributor-management portal.

## Product Boundary Principle

AutoDeploy integrates with proven underlying technologies (Docker, BuildKit, Git, SSH, reverse proxies, databases) to provide a unified, reliable operational layer without recreating them from scratch.
