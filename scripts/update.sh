#!/bin/sh
# Swap only application files. Never move, restore or initialize quiet.db.
set -eu
PATH=/usr/bin:/bin:/usr/sbin:/sbin
export PATH
root=/private/var/db/quiet
state=$root/state
plist=/Library/LaunchDaemons/local.quiet.daemon.plist
service=system/local.quiet.daemon
guard=/private/var/run/local.quiet.maintenance
fail() { echo "$*" >&2; exit 1; }
[ "$(uname -s)" = Darwin ] && [ "$(uname -m)" = arm64 ] && [ "$(id -u)" = 0 ] || fail "Use make update on Apple Silicon"
[ -f "$state/uid" ] && [ "$(cat "$state/uid")" = "${SUDO_UID:-}" ] || fail "Run make update as the original installer"
[ -f "$state/quiet.db" ] && [ -x "$root/bin/quietd" ] || fail "Existing installation required"
cmp -s "$plist" deploy/local.quiet.daemon.plist || fail "Service definition changed. A migration is required."
launchctl print "$service" >/dev/null || fail "Existing service unavailable"
umask 077
mkdir "$guard" || fail "Another maintenance operation is in progress"
stage=
stopped=no
complete=no
finish() {
  rc=$?
  trap - EXIT HUP INT TERM
  set +e
  if [ "$stopped" = yes ] && [ "$complete" = no ]; then
    echo "Restoring the previous release. Session data is unchanged." >&2
    launchctl bootout "$service" 2>/dev/null
    if [ -d "$stage/old" ]; then
      if [ -d "$root/bin" ]; then mv "$root/bin" "$stage/failed"; fi
      mv "$stage/old" "$root/bin"
    fi
    if [ -f "$stage/old-remove" ]; then mv "$stage/old-remove" "$state/remove.sh"; fi
    launchctl bootstrap system "$plist" || echo "Check launchd and docs/SYSTEM.md" >&2
  fi
  if [ -n "$stage" ] && [ ! -d "$stage/old" ]; then rm -rf "$stage"; fi
  rmdir "$guard"
  exit "$rc"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM
stage=$(mktemp -d "$state/release.XXXXXX")
mkdir "$stage/new"
chmod 755 "$stage/new"
for app in quiet quietly quietd quiet-admin; do
  lipo "bin/$app" -verify_arch arm64
  install -o root -g wheel -m 755 "bin/$app" "$stage/new/$app"
done
install -o root -g wheel -m 700 scripts/remove.sh "$stage/new-remove"
"$stage/new/quiet-admin" check
launchctl bootout "$service"
stopped=yes
"$stage/new/quiet-admin" offline
mv "$root/bin" "$stage/old"
mv "$stage/new" "$root/bin"
mv "$state/remove.sh" "$stage/old-remove"
mv "$stage/new-remove" "$state/remove.sh"
launchctl bootstrap system "$plist"
for n in 1 2 3 4 5 6 7 8; do
  if sudo -u "#$SUDO_UID" "$root/bin/quietly" doctor >/dev/null 2>&1; then
    complete=yes
    echo "Updated Quiet. Existing sessions and schedules retained."
    rm -rf "$stage"
    exit 0
  fi
  sleep 1
done
fail "New daemon failed its health check"
