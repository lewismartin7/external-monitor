# Changelog

## v1.0.1 - 2026-12-02

### Fixed
- Restored target recovery from `pending` to `up` on a successful check before outage threshold, with regression coverage for pending/down/recovered transitions (#10).
- Rejected unsupported `SMTP_TLS` modes and bounded SMTP dial/session duration to prevent stalled notification sessions (#11).

### Changed
- Migrated repository task tracking to GitHub Issues and removed Markdown todo tracking.
- Added a standard dev release runbook and verification gates in operations and repository instructions.
