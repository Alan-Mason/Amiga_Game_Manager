package main

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

// The folder window of Windows Explorer (IFileOpenDialog), called through COM.

var (
	ole32       = syscall.NewLazyDLL("ole32.dll")
	coInit      = ole32.NewProc("CoInitializeEx")
	coUninit    = ole32.NewProc("CoUninitialize")
	coCreate    = ole32.NewProc("CoCreateInstance")
	coFree      = ole32.NewProc("CoTaskMemFree")
	frontWindow = syscall.NewLazyDLL("user32.dll").NewProc("GetForegroundWindow")

	openDialogClass = syscall.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	openDialogID    = syscall.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
)

// Places in the objects' tables of functions
const (
	comRelease      = 2
	dialogShow      = 3
	dialogOptions   = 9
	dialogTitle     = 17
	dialogOK        = 18
	dialogResults   = 27
	arrayCount      = 7
	arrayItem       = 8
	itemName        = 5
	pickFolders     = 0x20 | 0x40 | 0x800 // folders, only real ones, that exist
	pickSeveral     = 0x200
	nameAsPath      = 0x80058000
	errorCancelled  = 0x800704C7
	apartmentThread = 0x2
)

type comObject struct{ table *[32]uintptr }

func (o *comObject) call(n int, args ...uintptr) uint32 {
	r, _, _ := syscall.SyscallN(o.table[n], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return uint32(r)
}
func failed(hr uint32) bool { return hr&0x80000000 != 0 }

func browse(title, button string, several bool) ([]string, error) {
	owner, _, _ := frontWindow.Call() // the page's window, which was just clicked: the folder window opens in front of it
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if r, _, _ := coInit.Call(0, apartmentThread); failed(uint32(r)) {
		return nil, errors.New("COM did not start")
	}
	defer coUninit.Call()
	var d *comObject
	if r, _, _ := coCreate.Call(uintptr(unsafe.Pointer(&openDialogClass)), 0, 1, uintptr(unsafe.Pointer(&openDialogID)), uintptr(unsafe.Pointer(&d))); failed(uint32(r)) || d == nil {
		return nil, errors.New("the folder window did not start")
	}
	defer d.call(comRelease)
	options := uintptr(pickFolders)
	if several {
		options |= pickSeveral
	}
	t, _ := syscall.UTF16PtrFromString(title)
	b, _ := syscall.UTF16PtrFromString(button)
	if failed(d.call(dialogOptions, options)) {
		return nil, errors.New("the folder window can't choose folders")
	}
	d.call(dialogTitle, uintptr(unsafe.Pointer(t)))
	d.call(dialogOK, uintptr(unsafe.Pointer(b)))
	if hr := d.call(dialogShow, owner); hr == errorCancelled {
		return []string{}, nil
	} else if failed(hr) {
		return nil, errors.New("the folder window did not open")
	}
	var l *comObject
	if failed(d.call(dialogResults, uintptr(unsafe.Pointer(&l)))) || l == nil {
		return nil, errors.New("the choice could not be read")
	}
	defer l.call(comRelease)
	var n uint32
	l.call(arrayCount, uintptr(unsafe.Pointer(&n)))
	out := []string{}
	for i := uint32(0); i < n; i++ {
		var item *comObject
		if failed(l.call(arrayItem, uintptr(i), uintptr(unsafe.Pointer(&item)))) || item == nil {
			continue
		}
		var p *uint16
		if !failed(item.call(itemName, nameAsPath, uintptr(unsafe.Pointer(&p)))) && p != nil {
			k := 0
			for *(*uint16)(unsafe.Add(unsafe.Pointer(p), 2*k)) != 0 {
				k++
			}
			out = append(out, syscall.UTF16ToString(unsafe.Slice(p, k)))
			coFree.Call(uintptr(unsafe.Pointer(p)))
		}
		item.call(comRelease)
	}
	return out, nil
}
