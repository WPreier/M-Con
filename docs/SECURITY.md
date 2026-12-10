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
# Sicherheit

Wie M-Con Kryptografie einsetzt, was mit RSA/ECDSA zu tun hat, wie Abhängigkeiten gepflegt werden und wie jederzeit ein Sicherheitsreport erzeugt wird.

## Schnell: Report erzeugen

Aus dem Repo-Root (Go 1.23+; `govulncheck` wird bei Bedarf installiert):

```bash
scripts/security-report.sh
# schreibt reports/security-YYYYMMDD-HHMMSS.md und gibt die Zusammenfassung auf stdout aus
```

Nur Abhängigkeiten / Advisories:

```bash
scripts/security-report.sh --deps-only
```

CI führt denselben Scan unter dem Job `security` aus (siehe `.github/workflows/ci.yml`).

## Krypto-Inventar (eigener Code)

M-Con implementiert **kein** RSA- und **kein** ECDSA-Signieren/-Verschlüsseln in Anwendungslogik. Öffentliche API- und Webhook-Authentizität basieren auf **HMAC-SHA256**. TLS-Zertifikate (oft RSA oder ECDSA) kommen nur über PEM-Dateien in den Go-`crypto/tls`-Stack.

| Einsatz | Algorithmus | Ort | Bewertung |
|---|---|---|---|
| Public-API-Signatur | HMAC-SHA256 **v2** (`mcon-request-v2`, kein v1) | `internal/auth` | Pflicht ab 0.2.7 |
| Webhook-Signatur | HMAC-SHA256 (`sha256=…`) | `internal/webhook` | aktuell |
| Inhalts-/Body-Hashes | SHA-256 | `internal/service`, `internal/message` | aktuell (Integrität, nicht Geheimhaltung) |
| AWS SES SigV4 | HMAC-SHA256 (Protokollvorgabe) | `internal/provider/ses` | von AWS vorgeschrieben |
| Admin-Token-Vergleich | `hmac.Equal` (konstante Zeit) | `internal/auth` | korrekt |
| Listener-TLS | Go `crypto/tls`, `MinVersion: TLS 1.2` | `internal/app` | Standard; Zertifikat-Algorithmus = PEM (oft RSA-2048 / ECDSA P-256) |
| SMTP-Client-TLS | TLS ≥ 1.2; optional `tls_ca_bundle` und `tls_allow_expired` | `internal/provider/smtp` | Ablaufdatum darf ignoriert werden. Kette und Name bleiben Pflicht. Vollständiges Abschalten der Prüfung verhindert den Start |
| OAuth-Token | HTTPS zu IdP (TLS der Gegenstelle) | `internal/provider/oauth` | keine eigene asymmetrische Crypto |

### RSA und ECDSA

- **Im M-Con-Code:** keine eigene RSA-/ECDSA-Nutzung → kein direkter Code-Migrationszwang.
- **Indirekt:** Server- und SMTP-Zertifikate können RSA oder ECDSA sein. RSA-2048 bleibt industriell üblich, steht aber unter längerfristigem Druck (größere Schlüssel, Post-Quantum-Diskussion). ECDSA P-256 ist schlanker; **Ed25519** (bzw. TLS mit Ed25519-Zertifikaten) ist der bevorzugte Nachfolger für neue Deployments, wo die PKI es erlaubt.
- **HMAC-SHA256** bleibt für die API die richtige Wahl, bis Clients asymmetrische Request-Signaturen brauchen.

## Migrationspfad

### Phase 0 — jetzt (ohne Breaking Change)

1. TLS-Listener: Zertifikate mit **ECDSA P-256** oder **Ed25519** ausstellen, wo möglich (Let's Encrypt liefert oft ECDSA; manuell/eigene CA: Ed25519 bevorzugen).
2. RSA-2048-Zertifikate weiter akzeptieren (Go/TLS), aber bei Erneuerung nicht mehr neu ausstellen.
3. Interne SMTP-CAs über `tls_ca_bundle`. `tls_allow_expired` nur, solange das Zertifikat abgelaufen und sonst vertrauenswürdig ist. Ziel bleibt ein gültiges Zertifikat. `tls_insecure_skip_verify` verhindert den Start.
4. Regelmäßig `scripts/security-report.sh` und CI-`security`-Job.

Beispiel Ed25519-Keypair (eigene CA / selbst signiert zum Test):

```bash
openssl genpkey -algorithm ED25519 -out /etc/mcon/tls/key.pem
openssl req -new -x509 -key /etc/mcon/tls/key.pem -out /etc/mcon/tls/cert.pem -days 825 \
  -subj "/CN=mcon.example.com"
# Rechte: 0640 root:mcon, siehe INSTALL.md
```

### Phase 1 — Deploy-Härtung (kein API-Bruch)

1. TLS-Konfiguration dokumentiert auf **TLS 1.3 bevorzugen** (Go verhandelt bereits 1.3, wenn Client und Cert es erlauben; `MinVersion` bleibt 1.2 für Alt-Clients).
2. Cipher-Suites den Go-Defaults überlassen (kein manuelles Schwächen).
3. Abhängigkeiten (besonders `modernc.org/sqlite`) zeitnah nachziehen.

### Phase 2 — optionale API-Weiterentwicklung (Breaking für Clients, wenn Pflicht)

Falls HMAC langfristig durch asymmetrische Signaturen ersetzt werden soll:

1. Neues Schema parallel: z. B. `X-MCon-Alg: ed25519` + Signatur über denselben Canonical-String.
2. Clients migrieren mit Dual-Accept (HMAC **oder** Ed25519).
3. Nach Übergangsfenster HMAC abschalten (Major-Release).
4. **Nicht** RSA-PKCS#1 v1.5 für neue Request-Signaturen einführen.

### Phase 3 — Post-Quantum (Beobachtung)

Go und die TLS-Ökosysteme übernehmen hybrid/PQ-Suite schrittweise. M-Con folgt dem stdlib-`crypto/tls`, sobald stabile Defaults verfügbar sind — kein eigener PQ-Crypto-Stack geplant.

## Abhängigkeiten

Direkte Module (`go.mod`):

| Modul | Rolle | Pflege / Zukunft |
|---|---|---|
| `gopkg.in/yaml.v3` | Config-Parse | Stabil, weit verbreitet; keine aktive Feature-Entwicklung nötig |
| `modernc.org/sqlite` | Pure-Go SQLite (ohne CGO) | Aktiv gepflegt (häufige Releases 2026, GitLab `cznic/sqlite`); Stand im Repo: siehe `go.mod` (Ziel: aktuelle Linie, z. B. v1.64+) |

Transitive (Auszug): `modernc.org/libc`, `modernc.org/mathutil`, `modernc.org/memory`, `github.com/google/uuid`, `golang.org/x/sys`, `golang.org/x/exp` — kommen über SQLite/Toolchain; Status über `go list -m all` und `govulncheck`.

Stdlib (`crypto/*`, `net/http`, `database/sql`, …) wird mit der **Go-Toolchain** aktualisiert. `go.mod` pinnt **Go 1.27.4** (Stand des letzten Security-Audits). Nach neuen Go-Point-Releases: Version anheben, `scripts/security-report.sh` und CI-`security` grün halten.

## Report-Inhalt

`scripts/security-report.sh` erzeugt u. a.:

1. Zeitstempel, Git-Commit, Go-Version, Modulpfad  
2. Krypto-Kurzinventar (Verweis auf dieses Dokument)  
3. `go list -m all`  
4. `govulncheck ./...` (OSV / Go-Vulnerability-DB)  
5. Exit-Code ≠ 0 bei gefundenen Advisories  

Artefakte liegen unter `reports/` (gitignored). Für Audits die Datei archivieren oder anhängen.

## Betriebliche Hinweise

- Secrets nur in `secrets.yaml` (`0440 root:mcon`), nie im Git.
- Public-Listener ohne Loopback: TLS Pflicht.
- Admin nur Loopback.
- HMAC-Secrets und Admin-Token ≥ 16 Zeichen (Validierung).

Weiterführend: [INSTALL.md](INSTALL.md), [CONFIG.md](CONFIG.md), [ARCHITECTURE.md](ARCHITECTURE.md).
