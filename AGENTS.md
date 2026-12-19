# Agent Instructions

This file is the recognized, canonical instruction source for this repository's AI coding sessions. Read relevant project documentation before making changes and preserve stricter repository-specific requirements.

## Task tracking

- Use GitHub Issues as the task tracker.
- Do not recreate `docs/todo.md`.
- Keep unrelated work untouched; stage/commit only the requested scope.

## Development environment

- Develop and run project checks in a Devin Cloud session or isolated local working clone. Keep clones separate from production data and application directories.
- Use `dev` for development and release preparation when the repository maintains a dedicated `dev` branch; otherwise follow its documented branch policy.
- Use disposable test data. Follow this repository's runbooks for any deployment or host-specific operation; do not treat development access as authorization to change a deployed environment.

## Release governance

1. Issues, commits, pushes, merged pull requests, and CI runs are not releases.
2. Record non-documentation changes in this app's changelog and run the repository's required checks. Documentation/process-only changes do not need an app release unless explicitly requested.
3. Do not create a release tag, publish a GitHub Release, or publish a release image without an explicit user release request.
4. Create and push a version tag that points to the exact tested commit from `dev` when this repository maintains that branch; otherwise use its documented release/source branch. Then publish the GitHub Release with matching release notes. For containerized apps, build and publish the GHCR image from that same commit and record its immutable digest; use the repository's documented artifact path for non-container projects.
5. The shared release process ends with the GitHub Release and required artifacts published and handed off. Apollo installation, deployment, and live verification are separate operations and must follow their own repository-specific runbook and authorization.
6. Project runbooks may specify artifact formats and separate validation or deployment procedures; they cannot make a release request authorize Apollo installation, deployment, or promotion.

## Standard app release workflow

### Development and release preparation

1. Review the intended changes and exact source revision; ensure required checks apply to that revision.
2. Update this app's changelog only.
3. Run required checks and report exact results.
4. Commit and push only scoped changes. Report the commit SHA and CI/check status. Without an explicit release request, stop before tagging or publishing and state that the release was not performed.

### After explicit release request

5. Create and push the requested version tag at the exact tested commit, then publish the GitHub Release from that tag.
6. For containerized projects, build and push the matching image to GHCR. Record the source SHA, release tag, image reference and immutable digest, and check results in the handoff.
7. For apps without a container image, publish the repository's documented release artifacts and include their references in the handoff.
8. A release request authorizes GitHub/GHCR publication only. It never authorizes Apollo installation, deployment, live verification, or promotion; require a separate explicit request and follow the applicable runbook. If publication or an artifact check is blocked, report the exact blocker and do not claim release completion.


## Dev Sandbox & Versioning Standards

- **Sandbox Outpost workspace:** Development sessions run on the `dev-sandbox` Devin Outpost worker against the mounted `dev-sandbox` share. `~/dev-sandbox/repos/<repo>` and `~/src/<owner>/<repo>` resolve to the same canonical checkout—do not create duplicate clones.
- **Version format:** All formal release tags, GitHub Releases, changelog headings, and final container image tags use UTC date format `vYYYY.MM.DD-rN` (for example, `v2026.12.19-r1`). Increment `rN` for each successful release on that UTC date; failed candidates do not consume a revision. Existing historical `v0.x.y` tags remain unchanged.
- **Digest reuse & human approval:** Build and scan a release candidate once under a non-release candidate reference, open a release PR to the repository's production branch as final human approval, and apply the final `vYYYY.MM.DD-rN` tag to the exact tested commit and already-scanned immutable image digest (verify digest is unchanged; never rebuild after scanning). Record any merge commit in release evidence; if a merge alters source content, block finalization and build a new candidate.
- **Ops boundary:** Final version tagging, GitHub Release publication, and Apollo deployment/promotion are separate, explicitly authorized Ops actions—never a side effect of Dev sessions, CI candidate builds, or PR merges.

## Release reporting

Report the source commit, release tag, published artifact references and image digest where applicable, checks performed, and any blocker. Report an Apollo installation only when it was performed and verified under its separate process.
## Adoption

- Track release-workflow adoption in a GitHub issue with acceptance criteria.
- Keep the issue open until one real release completes the applicable end-to-end workflow.


## Migrated repository-specific guidance

The following technical and product constraints were preserved from prior repository instructions. They remain applicable. Any older release sequencing that makes Observatory's pre-deployment scan, candidate check, or approval a prerequisite is superseded by the canonical release governance above; unrelated repository authorization and safety boundaries remain in force.

### Preserved from `.github/copilot-instructions.md`

# External Monitor repository instructions

Read [README](README.md), [architecture](docs/architecture.md), [operations](docs/operations.md), [testing](docs/testing.md), and [GitHub Issues](https://github.com/lewismartin7/external-monitor/issues) before changes. GitHub Issues is the sole source for tracking work.

- Keep the small Go standard-library implementation. The module and Docker build currently require Go 1.27.5. No third-party Go modules or frontend build exist.
- Preserve independent HTTP(S) checks, configured status/text matching, failure/recovery thresholds, pending email retries, certificate warning acknowledgement and multipart escaped HTML/plain-text mail.
- State is keyed by target name. Preserve alert counters and acknowledgement fields; plan backup, migration and rollback before changing persisted structures or identity rules.
- Use a separate local checkout and disposable storage. Never read into examples, commit or overwrite private .env, config/config.json, data files, target lists, email previews or backups. Keep public examples generic.
- Run go test ./... and go vet ./... for behavior changes. Existing tests use t.TempDir and do not contact targets or SMTP. Use go test -race ./... when supported for concurrency changes. Do not launch the app with production configuration for tests.
- The dashboard and status API have no authentication. Keep them LAN-only. Compose defaults to binding all host interfaces; do not describe that as enforced LAN isolation.
- One process owns each state file. Mutex protection is in-process only. Do not add replicas against shared storage.
- Config loads only at startup. Git/image updates do not update the private monitored target list. Env changes require container recreation; restart alone does not reload Compose environment.
- Production operations are separately authorized work. Do not deploy, restart, send test mail, edit infrastructure or use host ownership commands during routine development.
- Existing GitHub Actions tests/vets and publishes amd64 images on non-PR events. A push can publish an image; it does not update a remote container. Do not push as part of a documentation task.
- For release work, follow [Standard dev release runbook](docs/operations.md#standard-dev-release-runbook) only when explicitly requested. Do not run dev→prod steps unless explicitly requested.
- For explicit release requests, run step 5 using the runbook's default temporary-container verification path without extra confirmation prompts; only prompt when a blocker prevents execution.
- Update related docs with contract changes. Report checks actually run and distinguish source review from live verification.
