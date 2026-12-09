#!/bin/sh
# Generate a security report for M-Con (own crypto posture + dependencies).
# Usage:
#   scripts/security-report.sh           # full report to reports/ + stdout summary
#   scripts/security-report.sh --deps-only
#   scripts/security-report.sh --stdout  # only print, do not write reports/
set -eu

ROOT=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$ROOT"

DEPS_ONLY=0
WRITE=1
for arg in "$@"; do
  case "$arg" in
    --deps-only) DEPS_ONLY=1 ;;
    --stdout) WRITE=0 ;;
    -h|--help)
      sed -n '2,8p' "$0"
      exit 0
      ;;
    *)
      echo "unknown option: $arg" >&2
      exit 2
      ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "go is required" >&2
  exit 1
fi

# Prefer a short ASCII temp path (helps Git Bash on Windows).
if [ -z "${TMPDIR:-}" ] || [ ! -d "${TMPDIR:-}" ]; then
  export TMPDIR="${TMP:-/tmp}"
fi
export GOTMPDIR="${GOTMPDIR:-$TMPDIR}"

if ! command -v govulncheck >/dev/null 2>&1; then
  echo "installing govulncheck..."
  go install golang.org/x/vuln/cmd/govulncheck@latest
  export PATH="$(go env GOPATH)/bin:$PATH"
fi

STAMP=$(date -u +%Y%m%d-%H%M%S)
OUTDIR="$ROOT/reports"
OUTFILE="$OUTDIR/security-$STAMP.md"
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "nogit")
VERSION=$(tr -d ' \r\n' < VERSION 2>/dev/null || echo "unknown")
GOVER=$(go version)
MOD=$(go list -m)

TMP=$(mktemp)
trap 'rm -f "$TMP"' EXIT

{
  echo "# M-Con security report"
  echo
  echo "- Generated (UTC): $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "- Version: \`$VERSION\`"
  echo "- Commit: \`$COMMIT\`"
  echo "- Module: \`$MOD\`"
  echo "- Toolchain: \`$GOVER\`"
  echo
  if [ "$DEPS_ONLY" -eq 0 ]; then
    echo "## Crypto posture (application)"
    echo
    echo "See [docs/SECURITY.md](../docs/SECURITY.md) for the full inventory and RSA/ECDSA migration path."
    echo
    echo "| Area | Algorithm | Status |"
    echo "|---|---|---|"
    echo "| Public API / webhooks | HMAC-SHA256 | current |"
    echo "| Content hashes | SHA-256 | current |"
    echo "| SES SigV4 | HMAC-SHA256 (AWS required) | current |"
    echo "| Asymmetric app crypto (RSA/ECDSA/Ed25519) | none in app code | N/A — TLS certs only via PEM |"
    echo "| Listener TLS | Go crypto/tls, MinVersion TLS1.2 | prefer TLS1.3 + Ed25519/ECDSA certs |"
    echo
  fi
  echo "## Module graph (\`go list -m all\`)"
  echo
  echo '```'
  go list -m all
  echo '```'
  echo
  echo "## Vulnerability scan (\`govulncheck ./...\`)"
  echo
  echo '```'
  set +e
  govulncheck ./... >"$TMP" 2>&1
  VC=$?
  set -e
  cat "$TMP"
  echo '```'
  echo
  if [ "$VC" -eq 0 ]; then
    echo "**Result:** no called vulnerabilities reported by govulncheck."
  else
    echo "**Result:** govulncheck reported issues (exit $VC). Treat as fail for release gates."
  fi
  echo
  echo "## Next actions"
  echo
  echo "1. Review findings above and [docs/SECURITY.md](../docs/SECURITY.md)."
  echo "2. Refresh direct deps when advisories appear: \`go get modernc.org/sqlite@latest && go mod tidy && go test ./...\`"
  echo "3. Prefer Ed25519/ECDSA server certificates at renewal; do not introduce RSA for new request signatures."
} >"$TMP.full"

if [ "$WRITE" -eq 1 ]; then
  mkdir -p "$OUTDIR"
  cp "$TMP.full" "$OUTFILE"
  echo "wrote $OUTFILE"
fi

# Human summary on stdout
echo "M-Con security report — $VERSION @ $COMMIT"
echo "$GOVER"
if [ "$DEPS_ONLY" -eq 0 ]; then
  echo "Crypto: HMAC-SHA256 API/webhooks; no app-level RSA/ECDSA; TLS via PEM (prefer Ed25519/ECDSA)."
fi
tail -n 30 "$TMP" || true
exit "$VC"
