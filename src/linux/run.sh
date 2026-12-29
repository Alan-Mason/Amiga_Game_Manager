#!/bin/sh
# Shows the launcher on the THEA1200. Everything runs from memory (/tmp).
# While it is on screen, the THEA1200's own menu is paused. It always comes back when this script ends.
H=${CAR_HERE:-/tmp/whdcar}; M=${CAR_MNT:-/tmp/mnt}; P=${CAR_PROC:-/proc}; b=$H/busybox
say() { echo "$($b cut -d' ' -f1 /proc/uptime) $*"; }
menu=
save_log() { for d in "$M"/usb*/"AGM Data"; do [ -d "$d" ] && $b cp $H/log.txt "$d/log.txt"; done 2>/dev/null; $b sync; }
finish() {
  # the launcher makes a FAT32 stick read-only while nothing is written. If it stopped unexpectedly, undo that.
  for d in "$M"/usb*; do $b grep -q " $d vfat ro" /proc/mounts && $b mount -o remount,rw "$d" && say "$d open for writing again"; done
  [ -n "$menu" ] && kill -CONT "$menu" && say "THEA1200 menu goes on"
  save_log
  $b rmdir $H/started
  exit 0
}
trap finish EXIT
trap 'exit 1' TERM INT HUP
for p in $P/[0-9]*; do
  [ "$($b cat $p/comm 2>/dev/null)" = amiberry ] || continue
  parent=$($b sed -n 's/^PPid:[^0-9]*//p' $p/status)
  [ "$($b cat $P/$parent/comm 2>/dev/null)" = privhelperd ] || continue
  emu=${p##*/}; menu=$parent; break
done
[ -n "$menu" ] || { say "problem: the running emulator was not found"; exit 1; }
kill -STOP "$menu"; say "emulator $emu, menu $menu paused"
n=0
while s=$($b sed -n 's/^State:[^A-Z]*\([A-Z]\).*/\1/p' $P/$emu/status 2>/dev/null); [ -n "$s" ] && [ "$s" != Z ]; do
  n=$((n+1))
  [ $n = 60 ] && kill -TERM "$emu"
  [ $n = 80 ] && { say "problem: the emulator does not stop"; exit 1; }
  $b sleep 0.25
done
say "screen is free"
# the log of last time stays, for when the THEA1200 had to be switched off
for d in "$M"/usb*/"AGM Data"; do [ -f "$d/log.txt" ] && $b mv -f "$d/log.txt" "$d/log before.txt"; done 2>/dev/null
save_log   # in case the screen stays black and the THEA1200 is switched off
$H/launcher --here "$H" --mnt "$M" --menu "$menu"
say "launcher ended: $?"
