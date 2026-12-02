# AI Instructions

This file defines the repository-standard workflow for AI coding sessions.

## Instruction precedence

1. Follow this file.
2. Also follow `.github/copilot-instructions.md` if present.
3. Also follow `AGENTS.md` if present.
4. If instructions conflict, prefer the more restrictive rule.

## Tracking

- Use GitHub Issues as the task tracker.
- Do not recreate `docs/todo.md`.

## Dev release runbook (execute only when explicitly requested)

1. Review diff and release intent.
2. Include all intended dev-checkout release work (not just one file), verify exact revision and image identity (commit SHA + image tag/digest), and ensure checks ran against that same revision.
3. Update changelog for this app only.
4. Run required checks and report results briefly.
5. Commit and push scoped dev-release changes.
6. Deploy and verify the exact tested dev revision using the approved deployment path, with rollback ready. Focus on releasing that revision plus service-health and rollback-readiness evidence. Do not add extra product-specific operational workflows unless explicitly requested for that release.

## Release rules

- No cross-project references.
- No unrelated edits.
- No skipped verification.
- Flag blockers immediately.
- Do not run dev-to-prod unless explicitly requested.
- If deployment is managed outside this repo session (for example, external manager or manual gate), prepare release handoff + verification evidence here, then execute deployment only if/when allowed.
- If unrelated in-progress changes exist, isolate release scope with a reviewed file list and commit only release-scoped changes.

## Adoption

- Track runbook adoption in a GitHub issue with acceptance criteria.
- Keep that issue open until one real release executes end-to-end.
