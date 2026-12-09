#!/bin/sh
set -eu
PATH=/usr/bin:/bin:/usr/sbin:/sbin
export PATH
root=/private/var/db/quiet
admin=$root/bin/quiet-admin
plist=/Library/LaunchDaemons/local.quiet.daemon.plist
service=system/local.quiet.daemon
[ "$(id -u)" = 0 ] || exit 1
guard=/private/var/run/local.quiet.maintenance
mkdir "$guard" || { echo "Another maintenance operation is in progress" >&2; exit 1; }
trap 'rmdir "$guard"' EXIT
case "${1:-}" in
  uninstall)
    "$admin" check
    printf 'Uninstall Quiet and archive its schedules? Type UNINSTALL: '
    read -r answer
    [ "$answer" = UNINSTALL ] || exit 1
    action=remove ;;
  recovery)
    printf 'Stop the service and archive the installation? Type ARCHIVE: '
    read -r answer
    [ "$answer" = ARCHIVE ] || exit 1
    action=recover ;;
  *) exit 2 ;;
esac
restart=false
if launchctl print "$service" >/dev/null 2>&1; then
  launchctl bootout "$service"
  restart=true
fi
# Recheck under the daemon lock after bootout to close the precheck race.
if ! "$admin" "$action"; then
  if "$restart"; then launchctl bootstrap system "$plist"; fi
  exit 1
fi
archive=$(mktemp -d /private/var/db/quiet-archive.XXXXXX)
if [ -f "$plist" ]; then mv "$plist" "$archive/"; fi
mv "$root" "$archive/quiet"
echo "Quiet stopped. Root-only archive: $archive"
