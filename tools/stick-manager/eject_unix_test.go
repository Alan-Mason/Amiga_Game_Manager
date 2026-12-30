//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDeviceAt(t *testing.T) {
	mounts := `/dev/nvme0n1p2 / ext4 rw 0 0
/dev/sdb1 /run/media/me/AMIGA\040STICK exfat rw 0 0
/dev/sdc1 /media/me/A1200 vfat rw 0 0
tmpfs /media/me/ram tmpfs rw 0 0
`
	for at, dev := range map[string]string{"/run/media/me/AMIGA STICK": "/dev/sdb1", "/media/me/A1200": "/dev/sdc1", "/media/me/ram": "", "/media/me": ""} {
		if got := deviceAt(mounts, at); got != dev {
			t.Errorf("%s: %q, not %q", at, got, dev)
		}
	}
}

func TestPluggable(t *testing.T) {
	disk := func(path, file, text string) string {
		d := filepath.Join(t.TempDir(), path)
		os.MkdirAll(filepath.Join(d, "device"), 0o755)
		os.WriteFile(filepath.Join(d, file), []byte(text+"\n"), 0o644)
		return d
	}
	if pluggable("") || pluggable(disk("ata1/block/sda", "removable", "0")) || pluggable(disk("mmc/block/mmcblk0", "device/type", "MMC")) {
		t.Error("a disk inside the computer counts as a stick")
	}
	if !pluggable(disk("ata1/block/sdb", "removable", "1")) || !pluggable(disk("usb2/2-1/block/sdc", "removable", "0")) || !pluggable(disk("mmc/block/mmcblk1", "device/type", "SD")) {
		t.Error("a stick or card isn't seen")
	}
}

func TestMacStick(t *testing.T) {
	if !macStick("   Protocol:                  USB\n   Device Location:           External\n   Removable Media:           Removable\n") {
		t.Error("a USB stick isn't seen")
	}
	if macStick("   Protocol:                  Apple Fabric\n   Device Location:           Internal\n   Removable Media:           Fixed\n") || macStick("") {
		t.Error("the Mac's own disk counts as a stick")
	}
}

func TestToolError(t *testing.T) {
	for _, s := range []string{
		"Error unmounting /dev/sdb1: GDBus.Error:org.freedesktop.UDisks2.Error.DeviceBusy: Error unmounting /dev/sdb1: target is busy",
		"Unmount of disk4 failed: at least one volume could not be unmounted\nDissenter parent PPID 1",
	} {
		if got := toolError(s, exec.ErrNotFound); s != "" && got.Error() == inUse {
			t.Error("a missing tool is told as a stick in use")
		}
		if got := toolError(s, os.ErrInvalid); got.Error() != inUse {
			t.Error(got)
		}
	}
}
