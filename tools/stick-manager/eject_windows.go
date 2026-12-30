package main

import (
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

const (
	lockVolume     = 0x90018  // FSCTL_LOCK_VOLUME
	dismountVolume = 0x90020  // FSCTL_DISMOUNT_VOLUME
	deviceNumber   = 0x2D1080 // IOCTL_STORAGE_GET_DEVICE_NUMBER
	mediaRemoval   = 0x2D4804 // IOCTL_STORAGE_MEDIA_REMOVAL
	ejectMedia     = 0x2D4808 // IOCTL_STORAGE_EJECT_MEDIA
)

// stickDrive gives the removable drive that the folder is on, such as E:\, or "" when it's on another kind of disk.
func stickDrive(path string) string {
	v := filepath.VolumeName(path)
	if len(v) != 2 || v[1] != ':' {
		return ""
	}
	p, _ := syscall.UTF16PtrFromString(v + `\`)
	if kind, _, _ := driveType.Call(uintptr(unsafe.Pointer(p))); kind != 2 {
		return ""
	}
	return v + `\`
}

func control(h syscall.Handle, code uint32, in []byte, out []byte) error {
	var pin, pout *byte
	if len(in) > 0 {
		pin = &in[0]
	}
	if len(out) > 0 {
		pout = &out[0]
	}
	var n uint32
	return syscall.DeviceIoControl(h, code, pin, uint32(len(in)), pout, uint32(len(out)), &n, nil)
}

func openVolume(drive string, access uint32) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(`\\.\` + drive[:2])
	if err != nil {
		return syscall.InvalidHandle, err
	}
	return syscall.CreateFile(p, access, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
}

// device is the kind and number of the disk that a drive letter is on. It needs no rights on the disk.
func device(drive string) (id [8]byte, ok bool) {
	h, err := openVolume(drive, 0)
	if err != nil {
		return
	}
	defer syscall.CloseHandle(h)
	var out [12]byte
	if control(h, deviceNumber, nil, out[:]) != nil {
		return
	}
	copy(id[:], out[:])
	return id, true
}

// release writes everything to the volume and lets go of it, only if no program has a file open there. Nothing can use
// the volume until the handle is closed.
func release(drive string, wait time.Duration) (syscall.Handle, error) {
	h, err := openVolume(drive, syscall.GENERIC_READ|syscall.GENERIC_WRITE)
	if err != nil {
		return h, bad{"Windows didn't allow this program to eject the stick: " + err.Error()}
	}
	if tryFor(wait, func() error { return control(h, lockVolume, nil, nil) }) != nil {
		syscall.CloseHandle(h)
		return syscall.InvalidHandle, bad{inUse}
	}
	if err := control(h, dismountVolume, nil, nil); err != nil {
		syscall.CloseHandle(h)
		return syscall.InvalidHandle, bad{"Windows could not eject the stick: " + err.Error()}
	}
	return h, nil
}

// eject does what Microsoft describes for removable disks: lock, dismount, eject. A stick can have several drive letters.
func eject(drive string) error {
	all := []string{drive}
	if id, ok := device(drive); ok {
		for _, d := range listDrives() {
			if other, ok := device(d.Path); ok && d.Removable && d.Path != drive && other == id {
				all = append(all, d.Path)
			}
		}
	}
	var open []syscall.Handle
	defer func() {
		for _, h := range open {
			syscall.CloseHandle(h)
		}
	}()
	for _, d := range all {
		h, err := release(d, 8*time.Second)
		if err != nil {
			return err
		}
		open = append(open, h)
	}
	control(open[0], mediaRemoval, []byte{0}, nil) // not every stick knows this
	if err := control(open[0], ejectMedia, nil, nil); err != nil {
		return bad{"Windows could not eject the stick: " + err.Error()}
	}
	return nil
}
