#!/bin/sh
set -eu
HOME=$(mktemp -d)
export HOME SHELL=/bin/zsh PATH=/usr/bin:/bin
unset ZDOTDIR
trap 'rm -rf "$HOME"' EXIT
printf 'no\n' | sh scripts/path.sh
test ! -e "$HOME/.zshrc"
printf 'yes\n' | sh scripts/path.sh
test "$(readlink "$HOME/.local/bin/quietly")" = /private/var/db/quiet/bin/quietly
printf 'yes\n' | sh scripts/path.sh
test "$(grep -c 'Quiet CLI' "$HOME/.zshrc")" = 1
sh scripts/path.sh remove
test ! -L "$HOME/.local/bin/quietly"
echo keep > "$HOME/.local/bin/quietly"
printf 'yes\n' | sh scripts/path.sh
sh scripts/path.sh remove
test "$(cat "$HOME/.local/bin/quietly")" = keep
