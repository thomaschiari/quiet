#!/bin/sh
# Observations only. Contact the explicit target and an unrelated control.
set -eu
[ "$(uname -s)" = Darwin ] || { echo "Requires macOS" >&2; exit 2; }
[ "$#" = 2 ] || { echo "Usage: sh scripts/probe-macos.sh TARGET CONTROL" >&2; exit 2; }
sw_vers -productVersion
uname -m
for host in "$@"; do
  case "$host" in ''|*[!A-Za-z0-9.-]*|-*) exit 2;; esac
  printf '\n%s\n' "$host"
  dscacheutil -q host -a name "$host" || true
  for family in 4 6; do
    rc=0
    curl -q --noproxy "*" "-$family" -sS -o /dev/null -w "IPv$family HTTP %{http_code}\n" --max-time 8 "https://$host/" || rc=$?
    echo "curl exit $rc"
  done
done
