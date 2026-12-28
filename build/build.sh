#!/bin/sh
# Builds everything and makes releases/amiga-game-manager-<version>.zip. Run build/sysroot.sh once first.
# Needs: gcc-arm-linux-gnueabihf, gcc-m68k-linux-gnu, python3, zip, and amitools (pip install amitools) for the Amiga disks.
set -e
cd "$(dirname "$0")/.."; V=$(cat VERSION); O=build/out; R=$PWD/build/sysroot; A=arm-linux-gnueabihf; M=m68k-linux-gnu
[ -f "$R/fix/libc.so" ] || { echo "Run build/sysroot.sh first."; exit 1; }
rm -rf $O; mkdir -p $O releases; cp -r stick $O/stick; S=$O/stick; D="$S/AGM Data"

# the launcher, for the THEA1200's Linux (ARM)
$A-gcc -O2 -s -mfpu=neon -Wall -Wno-unused-result -Wno-format-truncation -nostdinc -isystem "$($A-gcc -print-file-name=include)" \
  -isystem "$R/usr/include/$A" -isystem "$R/usr/include" -I"$R/usr/include/SDL2" -I"$R/usr/include/$A/SDL2" \
  -DVERSION="\"$V\"" src/launcher/launcher.c -o "$D/launcher" -B"$R/usr/lib/$A" -L"$R/fix" -L"$R/usr/lib/$A" -L"$R/lib/$A" \
  -Wl,--allow-shlib-undefined -l:libSDL2-2.0.so.0 -l:libm.so.6

# The starter, for the emulated Amiga (68000), and the two disks that run it. LauncherStart is a ready-made copy of
# starter.c that is known to work on a real THEA1200. STARTER=new builds it afresh, which has not been tried there.
cp src/starter/LauncherStart $O/LauncherStart
if [ "$STARTER" = new ]; then
  $M-gcc -m68000 -Os -mpcrel -ffreestanding -fno-builtin -fno-stack-protector -nostdlib -static -Wl,--build-id=none -Wl,-T,src/starter/starter.ld src/starter/starter.c -o $O/starter.elf
  $M-objcopy -O binary $O/starter.elf $O/starter.bin
  python3 src/starter/hunk.py $O/starter.bin $O/LauncherStart
fi
printf 'C/LauncherStart\n' > $O/Startup-Sequence
xdftool "$S/Amiga Game Manager.adf" create + format Launcher ofs + boot install + makedir C + makedir S + write $O/LauncherStart C/LauncherStart + write $O/Startup-Sequence S/Startup-Sequence
xdftool $S/thea1200_system.hdf create size=2Mi + format Launcher ffs + boot install + makedir C + makedir S + write $O/LauncherStart C/LauncherStart + write $O/Startup-Sequence S/Startup-Sequence

cp src/linux/start.sh src/linux/run.sh "$D/"; mkdir -p "$D/source"; cp src/launcher/launcher.c src/starter/starter.c "$D/source/"
chmod +x "$D/launcher" "$D/busybox" "$D"/*.sh
Z=$PWD/releases/amiga-game-manager-$V.zip; rm -f "$Z"; (cd $S && zip -qrX "$Z" .); echo "made $Z"
