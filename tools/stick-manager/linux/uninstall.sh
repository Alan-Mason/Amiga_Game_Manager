#!/bin/sh
# Removes Amiga Game Manager Companion. Your games and your USB stick are not touched.
data="${XDG_DATA_HOME:-$HOME/.local/share}"; to="$data/amiga-game-manager-companion"
rm -f "$data/applications/amiga-game-manager-companion.desktop"
for f in companion icon.png "READ ME.txt" LICENSE.txt uninstall.sh; do rm -f "$to/$f"; done
rmdir "$to" 2>/dev/null
echo "Removed. Your settings and kept pictures are still in:"
echo "  ${XDG_CONFIG_HOME:-$HOME/.config}/Amiga Game Manager Companion"
