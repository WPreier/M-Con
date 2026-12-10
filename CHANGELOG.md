<!--
Copyright 2026 Wolfgang Preier

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
-->
# Changelog

All notable changes to M-Con are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.8] - 2026-12-10

### Changed

- SMTP `tls_allow_expired: true` akzeptiert ein bereits abgelaufenes Relay-Zertifikat. Kette und Servername bleiben geprüft. Ein Zertifikat, das bytegenau in `tls_ca_bundle` liegt, gilt auch ohne CA-Bit, wenn der Name passt. `tls_server_name` trennt den geprüften Namen von der Wahl-Adresse. Noch nicht gültige Zertifikate bleiben ein Fehler. `tls_insecure_skip_verify` verhindert den Start weiterhin.
- Operator docs aligned with 0.2.7: HMAC v2 and webhook v2 canonical strings, 32-byte secrets, SMTP `tls_ca_bundle` instead of verification bypass, `allow_external_content` for external spam.

## [0.2.7] - 2026-12-10

### Security
- Shared HMAC v2 request contract with tannbru; no legacy signature fallback.
- Mandatory nonce store; retain nonce throughout accepted timestamp window.
- Stronger secret length, SMTP certificate verification, outbound transport restrictions and explicit external spam-processing consent (see remediation document).

## [0.2.6] - 2026-12-09

### Fixed

- Pin Go to **1.27.4** in `go.mod` so CI installs the same patched toolchain that `govulncheck` clears locally.

## [0.2.5] - 2026-12-09

### Fixed

- Raise Go floor to **1.27.0+** so `govulncheck` matches a toolchain that already includes the 1.26.3+ stdlib security fixes.

## [0.2.4] - 2026-12-09

### Fixed

- Require Go **1.26.2+** (and CI `check-latest`) so `govulncheck` clears remaining stdlib advisories fixed in 1.26.2 (`crypto/tls`, `crypto/x509`, …).

## [0.2.3] - 2026-12-09

### Fixed

- Require Go **1.26.1+** so CI `govulncheck` clears known stdlib advisories fixed after 1.26.0 (`net/url`, `crypto/x509`, …).

## [0.2.2] - 2026-12-09

### Added

- Security program: `docs/SECURITY.md` (crypto inventory, RSA/ECDSA migration path), `scripts/security-report.sh`, CI `security` job, Dependabot for Go modules and Actions.

### Changed

- Upgraded `modernc.org/sqlite` to v1.64.0 (Go toolchain directive 1.26); refreshed transitive `modernc.org/libc` / `golang.org/x/sys`.

## [0.2.1] - 2026-12-08

### Added

- Manufacturer identity (Penguin Power Communication / Ing. Wolfgang Preier: address, phone, email, web, UID) in `AUTHORS.md`, `NOTICE`, README, and `GET /version`.
- Co-author credit for Cursor (`cursoragent@cursor.com`) in vendor metadata and docs.

## [0.2.0] - 2026-12-08

### Added

- Apache License 2.0 (`LICENSE`, `NOTICE`) covering the project as open source.
- Apache 2.0 copyright headers on source, docs, scripts, configs, deploy units, and web assets.

## [0.1.5] - 2026-11-25

### Added

- SMTP option `tls_insecure_skip_verify` to skip certificate verification for internal/self-signed/expired relay certs (`starttls` and `tls`).

## [0.1.4] - 2026-11-25

### Changed

- Local mail test uses dedicated ports `18687`/`18688` so it does not collide with a TLS production listener on `:8687`.
- Documented and detected the HTTP-vs-HTTPS mismatch (`Client sent an HTTP request to an HTTPS server`) in TESTING.md and `scripts/local-mail-test.sh`.

## [0.1.3] - 2026-11-25

### Added

- Local real-mail test harness: `configs/local/*.example` and `scripts/local-mail-test.sh` (SMTP Echtversand, Test-UI, documented in TESTING.md).
- Client configuration docs: `website` is a placeholder id, `allowed_from` requires full email addresses, `test_ui.client_key_id` must match.

### Changed

- INSTALL: start in `/usr/local/src`, expanded TLS section (Let's Encrypt copy vs symlink, `0640 root:mcon`, permission-denied troubleshooting).
- `mcon-ctl` accepts flags before or after the subcommand (e.g. `-config … health`).
- Mark `scripts/smoke.sh`, `scripts/bump-version.sh`, and `scripts/local-mail-test.sh` executable in git (`100755`).

## [0.1.2] - 2026-11-23

### Fixed

- Smoke test now asserts against `version.Version` instead of a hardcoded `0.1.0`, so CI stays green after patch bumps.

## [0.1.1] - 2026-11-23

### Added

- Detailed installation guide in `docs/INSTALL.md` (build, systemd paths, checklist, troubleshooting).

### Changed

- Documented production secrets path `/etc/mcon/secrets.yaml` (`0440`, `root:mcon`) in INSTALL, CONFIG, OPERATIONS, README, and the secrets example.

## [0.1.0] - 2026-11-22

### Added

- Initial M-Con mail service as a single Go binary for systemd.
- Public HMAC accept API and localhost admin API (health, metrics, reload, resend, replay).
- SQLite queue with idempotency, retries/backoff, and on-disk archive.
- Provider adapters: SMTP, SendGrid, Mailgun, Postmark, Resend, Brevo, SES, Gmail, Microsoft Graph, HTTP, discard.
- Optional spam pipeline (heuristics, Ollama, OpenRouter failover) and signed outbound webhooks.
- `mcon-ctl` CLI (`send`, `status --wait`, `resend`, `replay`, `health`, `version`).
- Admin test page under `/test/`, example configs, systemd unit, and docs (API, CONFIG, ARCHITECTURE, OPERATIONS, TESTING).
- SemVer via `VERSION`, Conventional Commits hook, and GitHub Actions CI.
