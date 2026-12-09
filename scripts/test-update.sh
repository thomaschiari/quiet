#!/bin/sh
# Exercise the actual update control flow using temporary paths and fake
# service/privilege commands. No production script accepts a root override.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for scenario in healthy locked activating failed; do
  (
  export scenario
  dir=$tmp/$scenario
  mkdir -p "$dir/mock" "$dir/root/state" "$dir/root/bin" "$dir/scripts" "$dir/deploy" "$dir/bin"
  sed -e 's|^PATH=.*|PATH=$PWD/mock:/usr/bin:/bin|' \
      -e 's|^root=.*|root=$PWD/root|' -e 's|^plist=.*|plist=$PWD/plist|' \
      -e 's|^guard=.*|guard=$PWD/guard|' -e 's/-o root -g wheel //g' scripts/update.sh > "$dir/test"
  cd "$dir"
  export SUDO_UID=501
  echo 501 > root/state/uid
  echo schedule > root/state/quiet.db
  echo old > root/state/remove.sh
  echo old > root/bin/quietd; chmod +x root/bin/quietd
  echo new > scripts/remove.sh
  echo plist > plist; cp plist deploy/local.quiet.daemon.plist
  for app in quiet quietly quietd; do echo new > "bin/$app"; done
  cat > bin/quiet-admin <<'ADMIN'
#!/bin/sh
case "$scenario/$1" in locked/check|activating/offline) exit 1;; esac
exit 0
ADMIN
  cat > mock/command <<'MOCK'
#!/bin/sh
case "${0##*/}" in
  id) echo 0;;
  uname) if [ "$1" = -s ]; then echo Darwin; else echo arm64; fi;;
  launchctl) echo "$1" >> actions;;
  sudo) [ "$scenario" != failed ];;
esac
MOCK
  chmod +x mock/command
  for tool in id uname launchctl sudo lipo sleep; do ln -s command "mock/$tool"; done
  rc=0
  sh test || rc=$?
  test "$(cat root/state/quiet.db)" = schedule
  test ! -e guard
  if [ "$scenario" = healthy ]; then
    test "$rc" = 0 && test "$(cat root/bin/quietd)" = new || exit 1
    test "$(cat root/state/remove.sh)" = new
  else
    test "$rc" != 0
    test "$(cat root/bin/quietd)" = old
    test "$(cat root/state/remove.sh)" = old
    if [ "$scenario" = locked ]; then test "$(cat actions)" = print; else test "$(tail -1 actions)" = bootstrap; fi
  fi
  echo "Update case passed: $scenario"
  )
done
