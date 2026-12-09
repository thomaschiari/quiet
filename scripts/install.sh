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
for bin in quiet quietd quiet-admin; do
  lipo "bin/$bin" -verify_arch arm64
done
echo "Install $root and $plist. Start with an empty policy."
[ "${1:-}" != --dry-run ] || exit 0
[ "$(id -u)" = 0 ] && [ "${SUDO_UID:-0}" -gt 0 ] || fail "Use make install as the intended non-root user"
umask 077
mkdir "$root"
chmod 0711 "$root"
mkdir "$root/state" "$root/bin"
chmod 0755 "$root/bin"
printf '%s\n' "$SUDO_UID" > "$root/state/uid"
install -o root -g wheel -m 755 bin/quiet bin/quietd bin/quiet-admin "$root/bin/"
install -o root -g wheel -m 700 scripts/remove.sh "$root/state/remove.sh"
"$root/bin/quiet-admin" init
install -o root -g wheel -m 644 deploy/local.quiet.daemon.plist "$plist"
launchctl bootstrap system "$plist"
