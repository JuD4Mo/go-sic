#!/bin/sh
# Installs Go(sic) for the current user under ~/.local and adds it to the
# application menu. Run ./uninstall.sh to remove it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
prefix="${XDG_DATA_HOME:-$HOME/.local/share}"
bin="$HOME/.local/bin"

mkdir -p "$bin" "$prefix/applications" "$prefix/icons/hicolor/256x256/apps"
install -m 755 "$here/gosic" "$bin/gosic"
install -m 644 "$here/gosic.png" "$prefix/icons/hicolor/256x256/apps/gosic.png"
sed "s|^Exec=gosic|Exec=$bin/gosic|" "$here/gosic.desktop" > "$prefix/applications/gosic.desktop"

command -v update-desktop-database >/dev/null 2>&1 && update-desktop-database -q "$prefix/applications" || true
command -v gtk-update-icon-cache >/dev/null 2>&1 && gtk-update-icon-cache -q -t "$prefix/icons/hicolor" || true

echo "Go(sic) installed to $bin/gosic"
case ":$PATH:" in
*":$bin:"*) ;;
*) echo "Note: $bin is not in your PATH; the app menu entry works anyway." ;;
esac
echo "It also needs zenity for file dialogs, and wl-clipboard or xclip for the clipboard."
