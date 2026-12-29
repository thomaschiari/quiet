#!/bin/sh
# Exercise actual update control flow with temporary paths and mock service,
# privilege and atomic-exchange commands. Native Go tests cover RENAME_SWAP.
# Production scripts do not accept a root or stage override.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for scenario in healthy permanent pending manual activating expired preflight incompatible swap_failed restart_failed stale_build delayed_candidate failed rollback_failed interrupted existing_stage; do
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
  # Treat the DB and hosts file as opaque; the updater may never alter them.
  printf 'session=%s\nclock-anchor=unchanged\n' "$scenario" > root/state/quiet.db
  cp root/state/quiet.db original.db
  printf '127.0.0.1 localhost\n0.0.0.0 example.org # quiet-managed-v1\n:: example.org # quiet-managed-v1\n' > hosts
  cp hosts original.hosts
  echo old > root/state/remove.sh
  for app in quiet quietly quietd quiet-admin; do
    echo old > "root/bin/$app"
    chmod +x "root/bin/$app"
  done
  echo new > scripts/remove.sh
  echo plist > plist; cp plist deploy/local.quiet.daemon.plist
  for app in quiet quietly quietd; do echo new > "bin/$app"; done
  if [ "$scenario" = existing_stage ]; then
    mkdir root/state/update-staged
    echo retained > root/state/update-staged/evidence
  fi
  cat > bin/quiet-admin <<'ADMIN'
#!/bin/sh
set -eu
case "$1" in
  update-check)
    echo check >> actions
    [ "$scenario" != incompatible ];;
  update-swap)
    echo swap >> actions
    stage=root/state/update-staged
    if [ "$scenario" = swap_failed ]; then exit 1; fi
    if [ "$scenario" = rollback_failed ] && [ -f root/bin/.quiet-update-candidate ]; then exit 1; fi
    # Only this test mock uses sequential renames. Actual helper uses one
    # macOS atomic exchange; the marker changes directories with the bundle.
    mv root/bin "$stage/mock-exchange"
    mv "$stage/bin" root/bin
    mv "$stage/mock-exchange" "$stage/bin"
    if [ "$scenario" = interrupted ] && [ -f root/bin/.quiet-update-candidate ]; then
      kill -TERM "$PPID"
    fi;;
  *) exit 2;;
esac
ADMIN
  cat > mock/command <<'MOCK'
#!/bin/sh
set -eu
case "${0##*/}" in
  id) echo 0;;
  uname) if [ "$1" = -s ]; then echo Darwin; else echo arm64; fi;;
  launchctl)
    cmp -s hosts original.hosts
    cmp -s root/state/quiet.db original.db
    test -x root/bin/quietd
    echo "$1 ${2:-}" >> actions
    case "$1/${2:-}" in
      print/*) :;;
      kickstart/-k)
        if [ "$(cat root/bin/quietd)" = new ]; then
          [ "$scenario" != restart_failed ] || exit 1
          echo "simulated candidate startup information" > root/state/update-staged/startup.log
        else
          [ "$(cat root/bin/quietd)" = old ]
        fi;;
      *) exit 1;;
    esac;;
  sudo)
    cmp -s hosts original.hosts
    cmp -s root/state/quiet.db original.db
    case "$4" in
      status)
        echo status >> actions
        [ "$scenario" != preflight ];;
      maintenance-health)
        echo health >> actions
        [ "$#" = 4 ]
        [ "$(cat root/bin/quietd)" = new ]
        case "$scenario" in
          stale_build|failed|rollback_failed) echo "simulated health failure" >&2; exit 1;;
          delayed_candidate)
            if [ "$(grep -c '^health$' actions)" -lt 3 ]; then
              echo "candidate not ready" >&2; exit 1
            fi;;
        esac;;
      *) exit 1;;
    esac;;
  lipo|sleep) :;;
esac
MOCK
  chmod +x mock/command
  for tool in id uname launchctl sudo lipo sleep; do ln -s command "mock/$tool"; done
  rc=0
  sh test >result 2>&1 || rc=$?
  cat result
  cmp -s root/state/quiet.db original.db
  cmp -s hosts original.hosts
  test "$(cat root/state/uid)" = 501
  test ! -e guard
  if grep -Eq '^(bootout|bootstrap)' actions; then exit 1; fi
  case "$scenario" in
    healthy|permanent|pending|manual|activating|expired|delayed_candidate)
      test "$rc" = 0
      test "$(cat root/bin/quietd)" = new
      test "$(cat root/state/remove.sh)" = new
      test ! -e root/bin/.quiet-update-candidate
      test ! -e root/state/update-staged
      test "$(grep -c '^swap$' actions)" = 1
      if [ "$scenario" = delayed_candidate ]; then
        test "$(grep -c '^health$' actions)" = 3
      else
        test "$(grep -c '^health$' actions)" = 1
      fi;;
    rollback_failed)
      test "$rc" != 0
      test "$(cat root/bin/quietd)" = new
      test -f root/bin/.quiet-update-candidate
      test -e root/state/update-staged/bin/quietd
      test "$(cat root/state/update-staged/bin/quietd)" = old;;
    existing_stage)
      test "$rc" != 0
      test "$(cat root/state/update-staged/evidence)" = retained
      test "$(cat root/bin/quietd)" = old;;
    *)
      test "$rc" != 0
      test "$(cat root/bin/quietd)" = old
      test "$(cat root/state/remove.sh)" = old
      test ! -e root/state/update-staged
      case "$scenario" in
        preflight|incompatible|swap_failed) ! grep -q '^kickstart' actions;;
        *) test "$(grep -c '^swap$' actions)" = 2
           grep -q '^kickstart -k$' actions
           case "$scenario" in stale_build|failed)
             grep -q "simulated health failure" result
             grep -q "simulated candidate startup information" result;;
           esac;;
      esac;;
  esac
  echo "Update case passed: $scenario"
  )
done
