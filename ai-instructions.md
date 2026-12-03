# AI Instructions

This file defines the baseline release governance standard for AI coding sessions in this repository.

## Instruction precedence

1. Follow this file.
2. Follow stricter repository-specific release/deployment constraints documented in this repository (for example: operations docs, architecture notes, or workflow guides).
3. If instructions conflict, prefer the more restrictive rule.

## Tracking

- Use GitHub Issues as the task tracker.
- Do not recreate `docs/todo.md`.

## Release governance policy

1. **Issue work is not a release.** Issue updates, commits, pushes, and CI completion do not by themselves constitute a release.
2. **All non-documentation changes are release-bound.** Code, behavior, runtime, or configuration changes must be documented in the app-only changelog and follow this repository's release process. Documentation/process-only changes do not require a release unless explicitly requested.
3. **State release need during development.** Clearly say whether the work requires a release. For documentation/process-only work, state **Release not needed — documentation/process-only change**. For non-documentation changes, state **Release needed**; after required checks pass, state **Release recommended** and wait for the user's explicit release request before executing release steps.
4. **Explicit release gate.** Never tag, publish a GitHub Release, or execute release deployment steps unless the user explicitly requests a release.
5. **Environment promotion gate.** Never run dev→prod promotion steps unless explicitly requested.
6. **Fast release, separate security cadence.** Once required release checks pass, do not delay the app release for Observatory's full security-scanning/remediation cycle. Observatory handles security scanning/remediation on its own cadence; installation remains subject to its check and approval policy.
## Standard dev release runbook (execute only when explicitly requested)

1. Review diff and release intent.
2. Include all intended dev-checkout release work (not just one file); identify the exact tested source revision and applicable artifact/image identity. Verify checks correspond to that revision. Reuse an already-built artifact when valid; do not require a new container build solely for every release.
3. Update the changelog for this app only.
4. Run required checks and report results briefly.
5. Commit and push only scoped dev-release changes.
6. Deploy/hand off through this repository's approved deployment path with rollback ready. After deployment, verify the exact released revision/artifact and service health; report any verification errors and resolve or roll back before calling the release complete.
7. If a new issue is found during release, create a GitHub issue with evidence and acceptance criteria, resolve it (or roll back if it blocks safe completion), and record the issue link and resolution in the release documentation/evidence.
## Required release gates

- **No tag or GitHub Release without an explicit user release request.** Repository convention alone does not override this gate.
- No cross-project references.
- No unrelated edits.
- No skipped verification.
- Flag blockers immediately.
- Do not run dev→prod unless explicitly requested.
- If deployment is managed outside this repo session, prepare release handoff and verification evidence here, then execute deployment only if/when allowed.
- If unrelated in-progress changes exist, isolate release scope with a reviewed file list and commit only release-scoped changes.
## Deployment routing

- This repository has no Apollo deployment path. Follow its repo-specific CI/artifact publication process; do not imply that publishing an image deploys a running service.
- If a separate authorized deployment path is established later, update this repo's instructions before using it.
## Release check-in behavior

- For a project with an Observatory-managed container, a published app release must be represented there as an available candidate using the repository's approved artifact/source mapping.
- The release signal/bridge may enqueue **refresh/check** for that app only; it must never install automatically as a side effect of publishing.
- Installation follows Observatory's existing policy: explicit manual approval or currently allowed automatic installation within its maintenance window, after checks pass.
- Security scanning/remediation follows Observatory's own cadence and does not hold up an app release that passed its required release checks.
- A local `git pull` alone is not a release signal or rollout trigger. If the repo has no Observatory-managed container, use its normal GitHub release channel without inventing an Observatory deployment path.
## Default verification path (unless blocked)

Use the repository's approved post-release verification path to confirm the exact released revision and service health. Prefer an already-built, immutable artifact tied to the tested revision; for containerized apps where available, use the `sha-<commit>` image. Do not force a new image build solely to satisfy this step. The applicable verification should use:

- A temporary verification runtime or equivalent isolated runtime when the repository supports one.
- Disposable config/state and disabled notifications/email where applicable.
- Health/status endpoint checks and logs, or repository-equivalent runtime checks.
- Cleanup of temporary verification resources.

Post-release verification is required. If the repository has no container/image path, use its documented runtime/artifact verification instead.
## Blocker rule

If access, runtime, artifact availability, port binding, or verification fails, stop the affected release step immediately and report the blocker. Do not claim the release is complete; create or update a tracking issue when follow-up work is needed, and resolve or roll back according to the repository's approved process.
## Required post-push reporting

After any code push, report:

- Commit SHA
- CI/check status
- Whether a release is needed; after checks pass, use **Release recommended** for non-documentation changes
- **Release not performed; awaiting explicit user release request.**
## Explicit release evidence output

On explicit release request, execute the full runbook and report:

- Exact released/deployed SHA or revision
- Checks run and results
- Rollback-ready immutable reference or equivalent rollback target
- Post-release deployment verification output and any errors/mitigations
- Any issue created during release and its resolution, documented in the release record

Create a tag or GitHub Release only when the user explicitly requests it. A repository workflow by itself is not authorization.
## Adoption

- Track runbook adoption in a GitHub issue with acceptance criteria.
- Keep that issue open until one real release executes end-to-end.
