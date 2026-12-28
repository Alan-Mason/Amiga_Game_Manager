#!/bin/sh
# Fetches the ARM libraries that the launcher is linked with, into build/sysroot.
# They come from Ubuntu 22.04, because the THEA1200's own C library is older than the ones in newer releases.
# Needs: curl, dpkg-deb. Nothing is installed on this machine.
set -e
cd "$(dirname "$0")"; mkdir -p debs sysroot; U=http://ports.ubuntu.com/ubuntu-ports
curl -sfL $U/dists/jammy/main/binary-armhf/Packages.gz | gzip -dc > debs/main
curl -sfL $U/dists/jammy/universe/binary-armhf/Packages.gz | gzip -dc > debs/universe
for p in libc6 libc6-dev linux-libc-dev libcrypt1 libsdl2-2.0-0 libsdl2-dev; do
  f=$(cat debs/main debs/universe | awk -v p="$p" '/^Package: /{k=($2==p)} k&&/^Filename: /{print $2; exit}')
  [ -n "$f" ] || { echo "not found: $p"; exit 1; }
  curl -sfL -o "debs/$p.deb" "$U/$f"; dpkg-deb -x "debs/$p.deb" sysroot; echo "$p"
done
# the C library's linker file names absolute paths, so write one that points here
R=$PWD/sysroot; L=arm-linux-gnueabihf; mkdir -p sysroot/fix
echo "OUTPUT_FORMAT(elf32-littlearm) GROUP ( $R/lib/$L/libc.so.6 $R/usr/lib/$L/libc_nonshared.a AS_NEEDED ( $R/lib/$L/ld-linux-armhf.so.3 ) )" > sysroot/fix/libc.so
