#!/bin/sh
# Same-schema update only. Keep launchd loaded and hosts rules in place.
# Never move, restore, initialize or replace quiet.db or the clock anchor.
set -eu
PATH=/usr/bin:/bin:/usr/sbin:/sbin
export PATH
root=/private/var/db/quiet
state=$root/state
plist=/Library/LaunchDaemons/local.quiet.daemon.plist
service=system/local.quiet.daemon
guard=/private/var/run/local.quiet.maintenance
stage=$state/update-staged
marker=.quiet-update-candidate
fail() { echo "$*" >&2; exit 1; }
[ "$(uname -s)" = Darwin ] && [ "$(uname -m)" = arm64 ] && [ "$(id -u)" = 0 ] || fail "Use make update on Apple Silicon"
[ -f "$state/uid" ] && [ "$(cat "$state/uid")" = "${SUDO_UID:-}" ] || fail "Run make update as the original installer"
[ -f "$state/quiet.db" ] && [ -x "$root/bin/quietd" ] || fail "Existing installation required"
cmp -s "$plist" deploy/local.quiet.daemon.plist || fail "Service definition changed. A migration is required."
launchctl print "$service" >/dev/null || fail "Existing service unavailable"
umask 077
mkdir "$guard" || fail "Another maintenance operation is in progress"
owned=no
# The marker moves with the candidate bundle in the atomic exchange. Unlike
# a shell flag set after the syscall, it also detects interruption at that boundary.
finish() {
  rc=$?
  trap - EXIT HUP INT TERM
  set +e
  keep=no
  if [ "$owned" = yes ] && [ -f "$root/bin/$marker" ]; then
    if [ -s "$stage/health.log" ]; then
      echo "Last candidate health check:" >&2
      cat "$stage/health.log" >&2
    fi
    if [ -s "$stage/startup.log" ]; then
      echo "Candidate startup diagnostics:" >&2
      cat "$stage/startup.log" >&2
    else
      echo "Candidate startup diagnostics unavailable; daemon may not have initialized." >&2
    fi
    echo "launchd candidate state:" >&2
    launchctl print "$service" 2>/dev/null | awk '/^[[:space:]]*(state|pid|runs|last exit code|program) = / { print }' >&2
    echo "Restoring the previous release. Session data is retained." >&2
    if "$stage/helper" update-swap; then
      mv -f "$stage/old-remove" "$state/remove.sh" || keep=yes
      if launchctl kickstart -k "$service" >/dev/null 2>&1; then
        restored=no
        for n in 1 2 3 4 5 6 7 8; do
          if sudo -u "#$SUDO_UID" "$root/bin/quietly" status >/dev/null 2>&1; then
            restored=yes
            break
          fi
          sleep 1
        done
        if [ "$restored" != yes ]; then keep=yes; fi
      else
        keep=yes
      fi
    else
      keep=yes
    fi
  fi
  if [ "$keep" = yes ]; then
    echo "Rollback could not be verified. Recovery files retained in $stage; see docs/SYSTEM.md." >&2
    rc=1
  elif [ "$owned" = yes ]; then
    rm -rf "$stage"
  fi
  rmdir "$guard"
  exit "$rc"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM
[ ! -e "$root/bin/$marker" ] && [ ! -L "$root/bin/$marker" ] || fail "An interrupted update needs inspection; see docs/SYSTEM.md"
mkdir "$stage" || fail "An interrupted update needs inspection; see docs/SYSTEM.md"
owned=yes
mkdir "$stage/bin"
chmod 755 "$stage/bin"
for app in quiet quietly quietd quiet-admin; do
  lipo "bin/$app" -verify_arch arm64
  install -o root -g wheel -m 755 "bin/$app" "$stage/bin/$app"
done
# A separate copy remains executable even after an exchange or rollback.
install -o root -g wheel -m 700 "$stage/bin/quiet-admin" "$stage/helper"
install -o root -g wheel -m 700 scripts/remove.sh "$stage/new-remove"
install -o root -g wheel -m 700 "$state/remove.sh" "$stage/old-remove"
: > "$stage/bin/$marker"
# Require healthy current enforcement and compatible state, NOT inactive locks.
# The current daemon stays alive through preflight/staging.
sudo -u "#$SUDO_UID" "$root/bin/quietly" status >/dev/null || fail "Current daemon is not healthy; inspect quietly doctor"
"$stage/helper" update-check
"$stage/helper" update-swap
# Replace the maintenance script atomically while the guard excludes removal.
mv -f "$stage/new-remove" "$state/remove.sh"
# Do not bootout/bootstrap: KeepAlive remains registered and existing hosts
# entries remain installed until the new daemon reconciles the same database.
echo "Restarting Quiet and checking the candidate build..."
launchctl kickstart -k "$service" || fail "Unable to restart Quiet"
# The daemon may be relaunched by KeepAlive with another PID. Require the
# freshly built CLI's embedded build identity, not just the first PID.
for n in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do
  if sudo -u "#$SUDO_UID" "$root/bin/quietly" maintenance-health >"$stage/health.log" 2>&1; then
    # Removing the live marker commits the release. Until then the previous
    # complete executable bundle is available for an atomic rollback.
    rm "$root/bin/$marker"
    echo "Updated Quiet. Active sessions, timers and schedules retained."
    exit 0
  fi
  sleep 1
done
fail "New daemon failed its health check"
