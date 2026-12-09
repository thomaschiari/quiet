#!/bin/sh
set -eu
[ "$(uname -s)" = Darwin ] && [ "$(uname -m)" = arm64 ] || {
  echo "Run in a native Apple Silicon macOS terminal." >&2
  exit 2
}
version=$(sw_vers -productVersion)
[ "${version%%.*}" -ge 14 ] || { echo "Requires macOS Sonoma 14 or newer" >&2; exit 2; }
sw_vers
go version
make test build
for binary in bin/quiet bin/quietly bin/quietd bin/quiet-trial bin/quiet-admin; do
  xcrun lipo "$binary" -verify_arch arm64
  xcrun vtool -show-build "$binary" | awk '
    $1 == "minos" { print; found=1; if ($2+0 > 14.0) exit 1 }
    END { if (!found) exit 1 }
  '
done
sh scripts/smoke.sh
