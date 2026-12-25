# Release Process

This document describes a repeatable maintainer release checklist. The repository does not currently contain a GoReleaser configuration or a release automation workflow, so the commands below create and verify a source tag and GitHub release manually. Do not announce binary or container artifacts unless they were actually built and attached.

## Before the release

1. Confirm the target commit is on `main` and the working tree is clean.
2. Review merged pull requests and write user-facing notes in `CHANGELOG.md` under the appropriate heading. Keep unreleased changes under `Unreleased`; move them into the versioned section for the release. This is a manual review step, not automated changelog generation.
3. Choose a Semantic Versioning tag: increment the patch number for compatible fixes, the minor number for backward-compatible features, and the major number for incompatible public changes. Use a prerelease suffix such as `v0.2.0-rc.1` when it is not ready for a stable release.
4. Run the checks supported by the current repository:

   ```bash
   go vet ./...
   go test -race ./...
   go build ./cmd/autodeploy
   ```

5. Check links and version references in the changelog and docs. Verify the selected commit and tag are the intended ones before publishing.

## Tag and publish

Create an annotated tag from the release commit and push it:

```bash
git switch main
git pull --ff-only
git status --short
git tag -a v0.2.0 -m "AutoDeploy v0.2.0"
git push origin v0.2.0
```

Replace `v0.2.0` with the chosen version. If using a fork, ensure `origin` points to the official repository before pushing a public release tag.

Create a GitHub release for the tag and paste the relevant changelog entries. For a local release draft, GitHub CLI can be used:

```bash
gh release create v0.2.0 --title "AutoDeploy v0.2.0" --notes-file release-notes.md
```

Create `release-notes.md` from the reviewed changelog text before running this command. Review the GitHub release page, tag, and notes after publication.

## Build artifacts and checksums

No prebuilt binaries or container images are currently promised by this repository. GoReleaser is not configured. When maintainers publish binaries, build each supported OS and architecture from the tagged source using the project's documented build process. Record the Go version, source tag, and build platform. Verify each artifact starts on a matching target before uploading. If container images are added later, publish the image digest alongside its tag and verify the digest after pulling it.

Generate SHA-256 checksums for the exact files being published:

```bash
sha256sum autodeploy-linux-amd64 autodeploy-linux-arm64 > SHA256SUMS
sha256sum --check SHA256SUMS
```

Upload the binaries and `SHA256SUMS` to the matching GitHub release. Users should download the checksum file from the same release and verify it before running an artifact:

```bash
sha256sum --check SHA256SUMS
```

Only use this verification command after downloading the checksum file and the named artifact into the same directory. Checksums detect accidental corruption; they do not establish publisher identity by themselves. Do not publish a checksum for an artifact that was rebuilt or modified after checksum generation.

## Rollback a bad release

1. Stop recommending the affected release and add a clear notice to the GitHub release page.
2. If a known-good release exists, direct users to that version and provide its checksum verification instructions.
3. If the tag points to the wrong commit, do not silently move it. Publish a corrected patch version and explain the replacement in the changelog and release notes.
4. Diagnose the failure, add a regression test when relevant, and document any data or configuration recovery steps before asking users to upgrade again.

The current skeleton has no application deployment state or database migrations, so it has no automated runtime rollback procedure. Future releases that add persistent migrations must document backup and compatibility requirements before release.
