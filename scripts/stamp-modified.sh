#!/usr/bin/env bash
# Stamp today's date on docs changed against origin/main in the caller's repo.
set -euo pipefail
script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
checker="$script_dir/../ruleset/scripts/check_modified.py"
if command -v python3 >/dev/null 2>&1; then
  exec python3 "$checker" --stamp "$@"
else
  exec python "$checker" --stamp "$@"
fi
