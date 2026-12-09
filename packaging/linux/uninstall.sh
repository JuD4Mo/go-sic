#!/bin/sh
# Removes what install.sh put under ~/.local.
set -eu
prefix="${XDG_DATA_HOME:-$HOME/.local/share}"
rm -f "$HOME/.local/bin/gosic" "$prefix/applications/gosic.desktop" \
  "$prefix/icons/hicolor/256x256/apps/gosic.png"
command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database -q "$prefix/applications" || true
echo "Go(sic) removed."
