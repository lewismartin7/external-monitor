# Architecture

## System boundaries

Run External Monitor on a host independent of the services it checks so it can detect outages from outside their network. The monitor uses outbound DNS, HTTP(S), and SMTP. Its dashboard and status API are intended for a trusted LAN. See [Installation](operations.md#installation) for the host and container settings.

## Source and dependencies

| Path | Responsibility |
| --- | --- |
| main.go | Configuration, polling, state transitions, SMTP transport, persistence and HTTP dashboard/API |
| email.go | Multipart MIME construction, display-name formatting, escaped HTML alert presentation |
| main_test.go | Unit tests using temporary config/state files, in-memory email rendering and local HTTP fixtures |
| go.mod | Module external-monitor; Go 1.27.5, standard library only |
| config/config.example.json | Generic configuration example; not the active target list |
| Dockerfile | Static Linux binary built with Go 1.27.5 Alpine; Alpine 3.25.1 runtime with CA roots and timezone data |
| compose.yaml / compose.build.yaml | Published image deployment / local build override |
| .github/workflows/container.yml | Test, vet, amd64 image build and conditional GHCR publishing |
| .github/dependabot.yml | Weekly Actions and Docker dependency update checks |

## Execution and concurrency

Startup reads config once, loads environment and saved state, optionally sends test mail, starts one goroutine per target, then serves HTTP. Each goroutine checks immediately and then on an interval ticker. The shared HTTP client has a total request timeout, TLS minimum 1.2 and rejects redirects once the redirect chain reaches five prior requests. Checks use GET with User-Agent ExternalMonitor/1.0. Success requires an allowed final HTTP status and, if set, a literal case-sensitive substring within the first 1 MiB of body. Oversized bodies are truncated without a separate size error. Certificate expiry comes from the final response's leaf certificate.

Each target serializes its own checks and notifications. Different targets run concurrently. A shared RWMutex protects state and serialization; SMTP runs outside that lock. Slow SMTP can delay the target's next check. There is no cross-process locking or graceful shutdown handler.

## Alert state

New targets start unknown. First success changes unknown to up. First failure changes unknown to pending; a later success from pending returns the target to up. The configured consecutive failure threshold changes status to down and queues DOWN. Recovery from down requires the success threshold and queues RECOVERED only if a DOWN mail was acknowledged. If DOWN delivery failed and successful probes begin before recovery threshold, the undelivered DOWN is canceled to avoid stale outage notifications. Certificate warnings are keyed by expiry date (YYYY-MM-DD) and acknowledged only after mail succeeds.

Known edge case: retry semantics intentionally favor truthful current state over delayed outage delivery once successful probes begin.

## Persistence and identity

STATE_FILE defaults to /data/state.json: a JSON object keyed by target name, values containing:

- name, url, status; consecutive_failures and consecutive_successes;
- last_checked, last_changed, latency_ms, http_status, detail;
- certificate_expires, certificate_warning_for;
- state_alert_pending, certificate_alert_pending, down_alert_sent, inactive_since.

Time values use Go time.Time JSON encoding. Every check and mail acknowledgement marshals the entire map, writes a sibling .tmp file (0600), then renames it. The parent is created with 0700 when missing. This is replacement-based persistence, not a transactional database or fsync durability guarantee. Save failures are logged and do not stop monitoring. A missing state file is treated as a normal first-install condition; other read failures, invalid JSON, null state entries, and target-name/key mismatches are logged at startup. Invalid state is not loaded, so monitoring starts with an empty in-memory state and may lose persisted alert counters and acknowledgements until the file is restored.

Target names are identities. Renaming a target starts a fresh identity; the old name is treated as removed and its saved state is retained as inactive for 30 days, then purged on a later startup reconciliation. Removed targets are no longer checked or shown in the API, and do not generate alerts. If a name returns during retention, its saved state is reactivated. Changing a URL under the same name preserves counters, status, and alert acknowledgements while refreshing the saved URL from config. Only one process may write a state file.

## HTTP contracts

| Route | Response |
| --- | --- |
| /healthz | HTTP 200, text/plain, ok followed by newline; process HTTP health only |
| /api/status | JSON object: site_name, targets array in config order, generated_at timestamp |
| / | Server-rendered escaped HTML cards with target status, URL, detail, latency and last check |
| Other paths | HTTP 404 through dashboard handler |

Handlers do not restrict HTTP methods or authenticate clients. There are no mutation/configuration APIs, live dashboard refresh, CORS policy or application TLS listener. /api/status exposes target addresses and diagnostic details. Health does not establish target health, SMTP delivery or state durability. The -healthcheck CLI always probes 127.0.0.1:8080, even if LISTEN_ADDR is overridden.

## Email delivery

SMTP supports implicit TLS or STARTTLS with minimum TLS 1.2. Unsupported SMTP_TLS mode values are rejected when mail is sent. SMTP sessions are bounded by dial and per-session timeouts so a stalled mail server cannot hang notification attempts indefinitely. Authentication uses smtp.PlainAuth when username is nonempty. Headers reject CR/LF in subject, sender and recipients; MIME uses quoted-printable text/plain and text/html alternatives. Presentation values are escaped.

See [Testing](testing.md) for current coverage and release checks.
