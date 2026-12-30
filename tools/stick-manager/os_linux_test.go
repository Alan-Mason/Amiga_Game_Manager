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

func TestFormats(t *testing.T) {
	m := "/dev/sdb1 /run/media/me/AMIGA\\040STICK exfat rw 0 0\n/dev/sdc1 /media/me/A1200 ntfs3 rw 0 0\n"
	if f := formatAt(m, "/run/media/me/AMIGA STICK"); f != "exfat" {
		t.Error(f)
	}
	if f := formatAt(m, "/media/me/A1200"); f != "ntfs3" {
		t.Error(f)
	}
	if f := macFormat("   Volume Name:               AMIGA\n   File System Personality:   MS-DOS FAT32\n   Type (Bundle):  msdos\n"); f != "MS-DOS FAT32" {
		t.Error(f)
	}
}
