#!/bin/sh
set -eu
HOME=$(mktemp -d /tmp/quiet.XXXXXX)
export HOME
pid=
stop() {
  if [ -n "$pid" ]; then
    kill "$pid" || true
    wait "$pid" || true
    pid=
  fi
}
trap 'stop; rm -rf "$HOME"' EXIT
start() {
  bin/quietd &
  pid=$!
  for i in 1 2 3 4 5; do
    if bin/quiet status >/dev/null 2>&1; then return; fi
    sleep 1
  done
  exit 1
}
start
bin/quiet create social --always
bin/quiet add social instagram.com
bin/quiet enable social
bin/quiet request-change social --disable
bin/quiet create stream --from 22:00 --to 19:00 --days mon-sun --timezone America/Sao_Paulo
bin/quiet add stream netflix.com
bin/quiet enable stream
bin/quiet create focus --manual
bin/quiet add focus youtube.com
bin/quiet enable focus
bin/quiet start focus --duration 1h30m
stop
start
bin/quiet status --json | grep -q CHANGE_PENDING
bin/quiet status --json | grep -q UNAVAILABLE
for name in social focus; do
  rc=0
  bin/quiet delete "$name" || rc=$?
  test "$rc" = 3
done
