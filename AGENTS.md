# Agent Instructions

This file is the recognized, canonical instruction source for this repository's AI coding sessions. Read relevant project documentation before making changes and preserve stricter repository-specific requirements.

## Task tracking

- Use GitHub Issues as the task tracker.
- Do not recreate `docs/todo.md`.
- Keep unrelated work untouched; stage/commit only the requested scope.

## Release governance

1. Issue work, commits, pushes, and CI are not releases.
2. All non-documentation changes are release-bound: document them in this app's changelog and follow this repository's release process. Documentation/process-only changes do not need a release unless explicitly requested.
3. During development, clearly state whether a release is needed. For docs/process-only work say **Release not needed — documentation/process-only change**. For code/behavior/runtime/configuration changes say **Release needed**; after required checks pass, say **Release recommended** and wait for an explicit user release request.
4. Never create a tag or GitHub Release without an explicit user release request. Repository convention or CI is not authorization.
5. Never run dev-to-production promotion unless explicitly requested.
6. Once the app's own release checks pass and the user explicitly triggers the release, deploy it to this repository's standard target and verify that revision is running. Apollo-targeted apps go to Apollo, except NL Rivers and Pharmacy Lens, whose standard release target is dev; promoting either to production is a separate workflow requiring a separate explicit request. Observatory's scan/remediation happens afterward and does not gate deployment to the standard target.

## Standard app release workflow

### Development and release preparation

1. Review the complete intended diff and release intent, including all intended dev-checkout work. Identify the exact source revision and applicable artifact/image identity; ensure required checks correspond to that revision. Reuse an already-built artifact if valid; do not require a new container build solely for each release.
2. Update the changelog for this app only.
3. Run required checks and briefly report exact results.
4. Commit and push only scoped changes. Report the commit SHA and CI/check status. If the user has not explicitly requested a release, state **Release recommended; release not performed, awaiting explicit user release request** for code/behavior/runtime/configuration changes, or **Release not needed — documentation/process-only change** for documentation/process-only work; stop before tagging, publishing, or deployment.

### After explicit release request

5. Create/publish the requested tag or GitHub Release and make the app artifact available. Publishing is not installation/deployment.
6. For Apollo-targeted apps other than NL Rivers and Pharmacy Lens, deploy the published release to Apollo through the repository's approved path and verify the exact deployed revision/artifact and service health. For NL Rivers and Pharmacy Lens, deploy the standard release to dev and verify it; production promotion is a separate documented process requiring a separate explicit request. Observatory scans after the standard deployment as time permits and may remediate images; scanning or approval does not gate that deployment. For apps without an Apollo target, use their documented release path.
7. Treat Observatory scanning and CVE remediation as post-release follow-up. For containers in Observatory's scope, later image remediation follows its normal exact-image checks and approval, or an explicitly saved per-container automatic policy. Track findings in an issue with evidence and remediation status; record the link and resolution/status in release documentation. Pending scanning or remediation does not make the standard release pending. For NL Rivers and Pharmacy Lens, production promotion remains a separate app-controlled release.
8. If release work discovers an issue that blocks safe publication or deployment, create a GitHub issue with evidence and acceptance criteria; stop or roll back the affected release and keep it pending until resolved. Non-blocking issues and later Observatory scan findings must also be tracked, but do not delay the initial deployment. Add issue links and resolution/status to release documentation/evidence.
## Deployment routing

- This repository has no Apollo deployment path. Follow its repo-specific CI/artifact publication process; publishing an image does not deploy a running service.
- Do not invent an Observatory deployment route unless an authorized one is established and documented.

## Verification and blockers

- Use the repository's required checks and approved post-deployment verification path. Verify the exact released/deployed SHA or revision and service health; for containerized apps verify the matching immutable artifact where applicable.
- Do not force a new image build solely to satisfy release verification. Use temporary/disposable runtime and state when the repo supports it; disable notifications/email during tests where applicable; check health/status and logs (or repo-equivalent evidence), then clean up temporary resources.
- Post-deployment verification is required. Surface and resolve deployment verification errors, or roll back, before reporting the initial release as successful.
- If access, runtime, artifact availability, port binding, or deployment verification blocks the initial release, stop that step and report the blocker. Do not claim deployment success. Track follow-up issues and retain the release status as pending/blocked until deployment is verified or explicitly rolled back. Observatory scan/remediation timing is not an initial-release blocker.
- After any code push, report the commit SHA and CI/check status, and whether a release is needed: for code/behavior/runtime/configuration changes, state **Release recommended; release not performed, awaiting explicit user release request** unless explicitly requested; for documentation/process-only changes, state **Release not needed — documentation/process-only change**.
- On release completion, report the deployed revision/artifact, checks/results, rollback target, deployment verification, and release-discovered issues with their resolution/status. Report Observatory scan/remediation separately; pending scans do not make a verified Apollo release incomplete.

## Adoption

- Track release-workflow adoption in a GitHub issue with acceptance criteria.
- Keep the issue open until one real release completes the applicable end-to-end workflow.

## Migrated repository-specific guidance

The following technical and product constraints were preserved from prior repository instructions. They remain applicable. Any older release sequencing that makes Observatory's pre-deployment scan, candidate check, or approval a prerequisite is superseded by the canonical release governance above; unrelated repository authorization and safety boundaries remain in force.

### Preserved from `.github/copilot-instructions.md`

# External Monitor repository instructions

Read [README](README.md), [architecture](docs/architecture.md), [operations](docs/operations.md), [testing](docs/testing.md), and [GitHub Issues](https://github.com/lewismartin7/external-monitor/issues) before changes. GitHub Issues is the sole source for tracking work.

- Keep the small Go standard-library implementation. The module and Docker build currently require Go 1.27.3. No third-party Go modules or frontend build exist.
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
