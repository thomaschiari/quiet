#!/bin/sh
# Only the invoking user manages their shell. No privileged process ever
# executes a command through the convenience link.
set -eu
[ "$(id -u)" != 0 ] || { echo "Run make as your normal account." >&2; exit 1; }
target=/private/var/db/quiet/bin/quietly
link=$HOME/.local/bin/quietly
line='export PATH="$PATH:$HOME/.local/bin" # Quiet CLI'
case "${SHELL:-}" in
  */bash) rc=$HOME/.bash_profile ;;
  */zsh) rc=${ZDOTDIR:-$HOME}/.zshrc ;;
  *) rc= ;;
esac
if [ "${1:-}" = remove ]; then
  if [ "$(readlink "$link" 2>/dev/null || :)" = "$target" ]; then rm "$link"; fi
  exit 0
fi
if [ "$(command -v quietly || :)" = "$link" ] && [ "$(readlink "$link" 2>/dev/null || :)" = "$target" ]; then exit 0; fi
if [ -e "$link" ] || [ -L "$link" ]; then
  [ "$(readlink "$link" 2>/dev/null || :)" = "$target" ] || { echo "Keeping existing $link. Use $target"; exit 0; }
fi
if command -v quietly >/dev/null 2>&1; then echo "Keeping existing quietly command. Use $target"; exit 0; fi
case ":$PATH:" in
  *":$HOME/.local/bin:"*) rc= ;;
  *) [ -z "$rc" ] || printf 'This adds ~/.local/bin to PATH in %s.\n' "$rc" ;;
esac
printf 'Install quietly in ~/.local/bin for this account? [y/N] '
read -r answer || answer=no
case "$answer" in
  y|Y|yes|Yes|YES) ;;
  *) echo "Use $target"; exit 0 ;;
esac
mkdir -p "$HOME/.local/bin"
if [ ! -L "$link" ]; then ln -s "$target" "$link"; fi
if [ -n "$rc" ] && ! grep -Fqx "$line" "$rc" 2>/dev/null; then
  printf '\n%s\n' "$line" >> "$rc"
fi
echo 'Run quietly in a new terminal, or run this now:'
echo 'export PATH="$PATH:$HOME/.local/bin"'
