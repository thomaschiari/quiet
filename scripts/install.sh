#!/bin/sh
set -eu
PATH=/usr/bin:/bin:/usr/sbin:/sbin
export PATH
root=/private/var/db/quiet
plist=/Library/LaunchDaemons/local.quiet.daemon.plist
fail() { echo "$*" >&2; exit 1; }
[ "$(uname -s)" = Darwin ] && [ "$(uname -m)" = arm64 ] || fail "Requires Apple Silicon macOS"
version=$(sw_vers -productVersion)
[ "${version%%.*}" -ge 14 ] || fail "Requires Sonoma or later"
for target in "$root" "$plist"; do
  if [ -e "$target" ] || [ -L "$target" ]; then fail "Already installed or conflicting path: $target"; fi
done
if launchctl print system/local.quiet.daemon >/dev/null 2>&1; then fail "Quiet already loaded"; fi
if grep -qE 'quiet-trial-v1|quiet-managed-v1' /private/etc/hosts; then fail "Resolve previous Quiet entries first"; fi
plutil -lint deploy/local.quiet.daemon.plist
for bin in quiet quietly quietd quiet-admin; do
  lipo "bin/$bin" -verify_arch arm64
done
echo "Install $root and $plist. Start with an empty policy."
[ "${1:-}" != --dry-run ] || exit 0
[ "$(id -u)" = 0 ] && [ "${SUDO_UID:-0}" -gt 0 ] || fail "Use make install as the intended non-root user"
umask 077
guard=/private/var/run/local.quiet.maintenance
mkdir "$guard" || fail "Another maintenance operation is in progress"
created=no
registered=no
finish() {
  rc=$?
  trap - EXIT HUP INT TERM
  set +e
  if [ "$rc" != 0 ] && [ "$created" = yes ] && ! launchctl print system/local.quiet.daemon >/dev/null 2>&1; then
    # Archive only this new installation. Never erase an existing state.
    archive=$(mktemp -d /private/var/db/quiet-incomplete.XXXXXX)
    if [ -n "$archive" ] && [ -d "$archive" ]; then
      if [ "$registered" = yes ]; then mv "$plist" "$archive/"; fi
      mv "$root" "$archive/quiet"
      echo "Incomplete installation archived in $archive" >&2
    fi
  fi
  rmdir "$guard"
  exit "$rc"
}
trap finish EXIT
trap 'exit 1' HUP INT TERM
mkdir "$root"
created=yes
chmod 0711 "$root"
mkdir "$root/state" "$root/bin"
chmod 0755 "$root/bin"
printf '%s\n' "$SUDO_UID" > "$root/state/uid"
install -o root -g wheel -m 755 bin/quiet bin/quietly bin/quietd bin/quiet-admin "$root/bin/"
install -o root -g wheel -m 700 scripts/remove.sh "$root/state/remove.sh"
"$root/bin/quiet-admin" init
install -o root -g wheel -m 644 deploy/local.quiet.daemon.plist "$plist"
registered=yes
launchctl bootstrap system "$plist"
