package main

import "testing"

func TestMountedDrives(t *testing.T) {
	l := mountedDrives(`/dev/nvme0n1p2 / ext4 rw 0 0
tmpfs /run/media tmpfs rw 0 0
/dev/sdb1 /run/media/me/AMIGA\040STICK exfat rw 0 0
/dev/sdc1 /media/me/A1200 vfat rw 0 0
/dev/sdc1 /media/me/A1200 vfat rw 0 0
/dev/sda3 /mnt/games ext4 rw 0 0
/dev/loop3 /media/me/image iso9660 ro 0 0
/dev/sda1 /boot/efi vfat rw 0 0
`)
	if len(l) != 3 || l[0] != (Drive{Path: "/run/media/me/AMIGA STICK", Name: "AMIGA STICK", Removable: true}) || l[1].Path != "/media/me/A1200" || l[2].Path != "/mnt/games" || l[2].Removable {
		t.Errorf("%+v", l)
	}
}
