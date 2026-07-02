# Load Databased secrets from `pass` into your shell environment.
#
# SAFE TO COMMIT: this file contains NO secrets — only references to entries in
# your `pass` store, plus non-secret connection details (host, port, db name).
# `pass` (GPG) protects the actual passwords; this script just says where to find
# them and assembles the connection strings for you.
#
# Usage — SOURCE it (don't execute it), so the exports land in your shell:
#
#     source examples/load-secrets.sh
#     go run ./cmd/collector -validate -config ~/databased/sources.json
#     go run ./cmd/collector          -config ~/databased/sources.json
#
# Not using `pass`? Swap the `pass show ...` calls for `op read ...` (1Password),
# `aws secretsmanager get-secret-value ...`, etc.

# Guard: must be sourced, not run — otherwise the exports vanish with the subshell.
if [ "${BASH_SOURCE[0]}" = "${0}" ]; then
  echo "Source this file, don't execute it:  source ${0}" >&2
  exit 1
fi

# Percent-encode a string so it's safe inside a URL — a password with "/", "@",
# ":" etc. (common in generated secrets) would otherwise break the connection
# string. Pure bash, no dependencies.
urlencode() {
  local s="$1" i c out=""
  for (( i = 0; i < ${#s}; i++ )); do
    c="${s:i:1}"
    case "$c" in
      [a-zA-Z0-9.~_-]) out+="$c" ;;
      *) printf -v c '%%%02X' "'$c"; out+="$c" ;;
    esac
  done
  printf '%s' "$out"
}

# --- Central metrics DB (collector writes here, API reads) -------------------
# Only the PASSWORD is secret and comes from pass. The rest are non-secret
# connection details with sensible defaults matching examples/central-app-role.sql;
# edit CENTRAL_DB_HOST to your database's endpoint (up to you whether to put this in pass or commit)
CENTRAL_DB_HOST="myapp-central.abc123.us-east-1.rds.amazonaws.com" # Should be behind an ACL... so not a huge deal if you commit... but up to you 
CENTRAL_DB_PORT="5432"
CENTRAL_DB_NAME="databased"
CENTRAL_DB_USER="databased_app"
CENTRAL_DB_SSLMODE="require"
CENTRAL_DB_PASSWORD="$(pass show databased/central-app)"   # ← the only secret

# The password IS url-encoded here, because we assemble the whole URL ourselves —
# a raw "/" or "@" would otherwise break parsing.
export CENTRAL_DB_URL="postgres://${CENTRAL_DB_USER}:$(urlencode "$CENTRAL_DB_PASSWORD")@${CENTRAL_DB_HOST}:${CENTRAL_DB_PORT}/${CENTRAL_DB_NAME}?sslmode=${CENTRAL_DB_SSLMODE}"

# --- Per-source reader passwords ---------------------------------------------
# These stay RAW — do NOT url-encode them. Your config references them as ${VAR},
# and the collector builds each source URL itself and url-encodes the password
# for you, so a "/" or "@" is handled. Encoding here too would double-encode it
# and auth would fail. (Names must match the ${VAR} refs in your sources config,
# e.g. examples/config.local-real.example.json.)
export MYAPP_READER_PW="$(pass show databased/myapp-reader)"
export OTHER_READER_PW="$(pass show databased/other-reader)"

echo "Databased secrets loaded into this shell." >&2
