#!/bin/sh
# Makes the Windows installer, the Mac disk image, the Linux archive and the zips in out/. Works on Linux.
# The .syso file gives the Windows program its icon: icon/make.sh makes it.
set -e
cd "$(dirname "$0")"
V=$(cat VERSION); R=${RCODESIGN:-rcodesign}; F="-s -w -X main.version=$V"
rm -rf out; mkdir -p out/win "out/mac/Amiga Game Manager Companion.app/Contents/MacOS" "out/mac/Amiga Game Manager Companion.app/Contents/Resources"
export CGO_ENABLED=0
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$F -H windowsgui" -o "out/win/Amiga Game Manager Companion.exe" .
GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "$F" -o out/arm64 .
GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags "$F" -o out/amd64 .
A="out/mac/Amiga Game Manager Companion.app"
"$R" macho-universal-create -o "$A/Contents/MacOS/stick-manager" out/arm64 out/amd64
chmod 755 "$A/Contents/MacOS/stick-manager"
cp icon/icon.icns "$A/Contents/Resources/"
cat > "$A/Contents/Info.plist" <<P
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Amiga Game Manager Companion</string>
<key>CFBundleIdentifier</key><string>a1200.stick-manager</string>
<key>CFBundleExecutable</key><string>stick-manager</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>$V</string>
<key>CFBundleVersion</key><string>$V</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>NSRemovableVolumesUsageDescription</key><string>This lets the program see and copy games on your USB stick.</string>
<key>NSHighResolutionCapable</key><true/>
<key>NSHumanReadableCopyright</key><string>Copyright 2026 Alan-Mason. GPL-3.0</string>
<key>NSAppTransportSecurity</key><dict><key>NSAllowsLocalNetworking</key><true/><key>NSAllowsArbitraryLoadsInWebContent</key><true/></dict>
</dict></plist>
P
"$R" sign "$A"
for d in win mac; do sed 's/$/\r/' "READ ME.txt" > "out/$d/READ ME.txt"; cp LICENSE.txt "out/$d/LICENSE.txt"; done
(cd out/win && zip -qr "../amiga-game-manager-companion-$V-windows.zip" .)
(cd out/mac && zip -qr "../amiga-game-manager-companion-$V-mac.zip" .)
makensis -V2 -DV="$V" setup.nsi
# A disk image the Mac way: drag the program to Applications.
mkdir out/dmg; cp -R out/mac/. out/dmg/; ln -s /Applications out/dmg/Applications
genisoimage -quiet -V "Game Manager $V" -D -R -no-pad -o "out/Amiga Game Manager Companion $V.dmg" out/dmg
# Linux: one archive for PCs and for ARM, such as a Raspberry Pi with a 64-bit system.
L="out/linux/amiga-game-manager-companion"; mkdir -p "$L"
for a in amd64 arm64; do GOOS=linux GOARCH=$a go build -trimpath -ldflags "$F" -o "$L/companion-$a" .; done
cp linux/install.sh linux/uninstall.sh icon/icon.png "READ ME.txt" LICENSE.txt "$L/"; chmod 755 "$L"/*.sh "$L"/companion-*
tar -C out/linux --owner=0 --group=0 --numeric-owner -czf "out/Amiga-Game-Manager-Companion-Linux.tar.gz" amiga-game-manager-companion
