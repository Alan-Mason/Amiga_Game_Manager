package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"
)

var (
	kernel    = syscall.NewLazyDLL("kernel32.dll")
	driveType = kernel.NewProc("GetDriveTypeW")
	freeSpace = kernel.NewProc("GetDiskFreeSpaceExW")
	volume    = kernel.NewProc("GetVolumeInformationW")
	drives    = kernel.NewProc("GetLogicalDrives")
	setMode   = kernel.NewProc("SetErrorMode")
	msgBox    = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")
)

func listDrives() (l []Drive) {
	setMode.Call(1) // no "insert a disk" window for an empty card reader
	mask, _, _ := drives.Call()
	for i := 0; i < 26; i++ {
		if mask>>i&1 == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		p, _ := syscall.UTF16PtrFromString(root)
		kind, _, _ := driveType.Call(uintptr(unsafe.Pointer(p)))
		if kind == 5 { // CD
			continue
		}
		d := Drive{Path: root, Removable: kind == 2}
		if kind != 4 { // asking a network drive that is away takes long
			var name [261]uint16
			ok, _, _ := volume.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&name[0])), 261, 0, 0, 0, 0, 0)
			if ok == 0 {
				continue
			}
			d.Name = syscall.UTF16ToString(name[:])
		}
		l = append(l, d)
	}
	return l
}

// diskID is the serial number that a disk got when it was formatted.
func diskID(path string) string {
	p, err := syscall.UTF16PtrFromString(filepath.VolumeName(path) + `\`)
	if err != nil {
		return ""
	}
	var serial uint32
	volume.Call(uintptr(unsafe.Pointer(p)), 0, 0, uintptr(unsafe.Pointer(&serial)), 0, 0, 0, 0)
	return strconv.FormatUint(uint64(serial), 16)
}

func freeBytes(path string) (int64, bool) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, false
	}
	var free uint64
	ok, _, _ := freeSpace.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	return int64(free), ok != 0
}

// openPage shows the page in a window of its own with Edge, which Windows has, or else in the usual browser.
func openPage(url string) {
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		edge := filepath.Join(os.Getenv(v), `Microsoft\Edge\Application\msedge.exe`)
		if _, err := os.Stat(edge); err == nil && exec.Command(edge, "--app="+url, "--window-size=1500,900").Start() == nil {
			return
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func sayError(s string) {
	t, _ := syscall.UTF16PtrFromString(s)
	c, _ := syscall.UTF16PtrFromString("Amiga Game Manager Companion")
	msgBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

// stickFormat gives how the stick is formatted, such as exFAT, or "" when that isn't known.
func stickFormat(at string) string {
	p, err := syscall.UTF16PtrFromString(filepath.VolumeName(at) + `\`)
	if err != nil {
		return ""
	}
	var format [261]uint16
	volume.Call(uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&format[0])), 261)
	return syscall.UTF16ToString(format[:])
}
