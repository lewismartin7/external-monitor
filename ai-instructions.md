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

1. **Issue work is not a release.** Commits, pushes, and CI completion do not equal a release.
2. **Release requires explicit request.** Do not tag, publish a GitHub Release, or execute release deployment steps unless the user explicitly requests a release.
3. **Post-CI release state for code changes.** After required checks pass for code changes, mark status as **release recommended** and wait for explicit user go-ahead.
4. **Docs/process-only updates.** Documentation or process-only changes do not require a release unless explicitly requested.
5. **Environment promotion gate.** Do not run any dev→prod promotion steps unless explicitly requested.
6. **Fast release + gated install model.** Ship once release checks pass; security scanning/remediation can proceed on normal cadence. Installation remains gated by check + approval policy.
## Standard dev release runbook (execute only when explicitly requested)

1. Review diff and release intent.
2. Include all intended dev-checkout release work (not just one file), verify exact revision and image identity (commit SHA + image tag/digest where applicable), and ensure checks ran against that same revision.
3. Update changelog for this app only.
4. Run required checks and report results briefly.
5. Commit and push scoped dev-release changes.
6. Deploy and verify the exact tested dev revision using the approved deployment path, with rollback ready. Focus on releasing that revision plus service-health and rollback-readiness evidence. Do not add extra product-specific operational workflows unless explicitly requested for that release.
7. **Post-release verification is mandatory.** Surface and handle release-time verification errors in the same release flow. A release must not be reported complete while required verification is unresolved.
## Required release gates

- **No tag or GitHub Release without explicit user release request.**
- No cross-project references.
- No unrelated edits.
- No skipped verification.
- Flag blockers immediately.
- Do not run dev→prod unless explicitly requested.
- If deployment is managed outside this repo session (for example, external manager or manual gate), prepare release handoff + verification evidence here, then execute deployment only if/when allowed.
- If unrelated in-progress changes exist, isolate release scope with a reviewed file list and commit only release-scoped changes.

## Deployment routing

- This repository does **not** deploy to Apollo through this release workflow.
- Perform source validation and release evidence here; treat deployment as out-of-scope unless explicitly directed otherwise.

## Release check-in behavior

- A GitHub release should still be treated as a release candidate signal for tracking, but it does not enter an Observatory rollout path for this repository.
- `git pull` in a local checkout alone is not a release rollout signal.
- Any rollout path for this repository must be explicitly requested and separately authorized.

## Default verification path (unless blocked)

Use a default release verification path that uses:

- Exact immutable artifact tied to the tested revision (for containerized apps, `sha-<commit>` image).
- Temporary verification runtime (container or equivalent isolated runtime).
- Disposable config/state.
- Notifications/email disabled for verification when applicable.
- Health/status endpoint checks and logs (or repository-equivalent checks).
- Cleanup of temporary verification resources.

Do **not** require a brand-new container build for every release unless this repository's stricter rules explicitly require one. Reuse an already-built tested artifact when valid.
## Blocker rule

If access, runtime, artifact availability, port binding, or verification fails: stop immediately and report blocker; do not continue release steps. Keep the release status as pending/blocked until resolved or explicitly rolled back.
## Required post-push reporting

After any code push, always report:

- Commit SHA
- CI/check status
- **Release not performed; awaiting explicit release request.**

## Explicit release evidence output

On explicit release request, execute the full runbook and report:

- Exact deployed SHA/revision
- Checks run and results
- Rollback-ready immutable reference
- Deployment verification output
- Post-release verification outcome and any release-time errors/mitigations

Only then create tag and GitHub Release when explicitly requested by user or required by that repo's approved release workflow.
## Adoption

- Track runbook adoption in a GitHub issue with acceptance criteria.
- Keep that issue open until one real release executes end-to-end.
