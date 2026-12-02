# Changelog

## v1.0.2 - 2026-12-02

### Fixed
- Prevented stale undelivered `DOWN` alerts from being retried after successful probes begin, avoiding contradictory outage emails with HTTP 200 details (#16).

### Changed
- Expanded automated test coverage for HTTP handlers, retry/recovery semantics, certificate warning behavior, persistence/restart paths, and concurrent checks (#12).
- Standardized release-governance instructions in `ai-instructions.md`.

## v1.0.1 - 2026-12-02

### Fixed
- Restored target recovery from `pending` to `up` on a successful check before outage threshold, with regression coverage for pending/down/recovered transitions (#10).
- Rejected unsupported `SMTP_TLS` modes and bounded SMTP dial/session duration to prevent stalled notification sessions (#11).

### Changed
- Migrated repository task tracking to GitHub Issues and removed Markdown todo tracking.
- Added a standard dev release runbook and verification gates in operations and repository instructions.
