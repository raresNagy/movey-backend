#!/bin/zsh 
set -euo pipefail

# ensure Postgres.app binaries on PATH (optional)
export PATH="$PATH:/Applications/Postgres.app/Contents/Versions/15/bin"

# export DATABASE_URL from .env if present
if [ -f .env ]; then
  set -a
  source .env
  set +a
fi

# If .env points at Docker's `db` hostname, replace it with localhost so
# processes running on the host (Postgres.app) can connect.
if [ -n "${DATABASE_URL:-}" ]; then
  if printf '%s' "$DATABASE_URL" | grep -q '@db:'; then
    DATABASE_URL=$(printf '%s' "$DATABASE_URL" | sed 's/@db:/@localhost:/')
    export DATABASE_URL
    echo "dev.sh: DATABASE_URL rewritten to use localhost"
  fi
fi

# Start air (assumes Postgres.app is running and DB initialized)
air