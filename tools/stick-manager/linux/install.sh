#!/bin/sh
# Installs Amiga Game Manager Companion for you only. It needs no root.
set -e
cd "$(dirname "$0")"
case "$(uname -m)" in
	x86_64|amd64) a=amd64 ;;
	aarch64|arm64) a=arm64 ;;
	*) echo "There is no version for this processor ($(uname -m))."; exit 1 ;;
esac
data="${XDG_DATA_HOME:-$HOME/.local/share}"; to="$data/amiga-game-manager-companion"
mkdir -p "$to" "$data/applications"
cp "companion-$a" "$to/companion.new"; chmod 755 "$to/companion.new"
mv -f "$to/companion.new" "$to/companion" # works while an older version is running
cp icon.png "READ ME.txt" LICENSE.txt uninstall.sh "$to/"; chmod 755 "$to/uninstall.sh"
cat > "$data/applications/amiga-game-manager-companion.desktop" <<E
[Desktop Entry]
Type=Application
Name=Amiga Game Manager Companion
Comment=Copy Amiga games to the USB stick for Amiga Game Manager
Exec="$to/companion"
Icon=$to/icon.png
Terminal=false
StartupWMClass=amiga-game-manager-companion
Categories=Utility;Game;
E
update-desktop-database "$data/applications" 2>/dev/null || true
echo "Installed. Start Amiga Game Manager Companion from your applications menu, or with:"
echo "  \"$to/companion\""
echo "To remove it: \"$to/uninstall.sh\""
