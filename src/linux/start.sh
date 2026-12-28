#!/bin/sh
# The kernel runs this as root. It must return at once.
b=/tmp/whdcar/busybox
$b mkdir /tmp/whdcar/started 2>/dev/null || exit 0
echo > /sys/kernel/uevent_helper
$b setsid $b sh /tmp/whdcar/run.sh </dev/null >/tmp/whdcar/log.txt 2>&1 &
exit 0
