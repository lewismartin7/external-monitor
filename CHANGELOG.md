# Changelog

## Unreleased

## v2026.12.28-r1 - 2026-12-28

### Changed
- Updated the runtime image to Alpine 3.25.1 to include fixes for scanned BusyBox and OpenSSL vulnerabilities.
- Defined target identity by name, preserving state for same-name URL changes and retaining removed target state for 30 days before cleanup (#13).

### Fixed
- Logged state read and decode failures at startup while keeping a missing first-run state file quiet (#9).

### Changed
- Made the Compose image reference configurable with `MONITOR_IMAGE` and expanded Docker build-context exclusions for private state and backups (#8).

### Changed
- Updated the Go toolchain and Docker build image to Go 1.27.5.
- Made alert email footer and startup test email provider-neutral instead of naming a specific host platform or SMTP provider.

### Fixed
- Corrected broken relative documentation links and stale test-suite description.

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
