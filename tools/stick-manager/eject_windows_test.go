package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// TestRelease needs a drive that may be let go of, such as V:\ on a virtual disk: test/eject.py makes one. Windows never
// calls a virtual disk removable, so the last step, the eject itself, can only be tried with a real stick.
func TestRelease(t *testing.T) {
	drive := os.Getenv("STICKMANAGER_TESTDRIVE")
	if drive == "" {
		t.Skip("no test drive")
	}
	if _, ok := device(drive); !ok {
		t.Error("the disk's number can't be read")
	}
	if stickDrive(drive) != "" || stickDrive(`C:\Users`) != "" || stickDrive(`\\server\games`) != "" {
		t.Error("a disk that isn't removable counts as a stick")
	}
	name := filepath.Join(drive, "game.lha")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := release(drive, time.Second); err == nil || err.Error() != inUse {
		t.Error("with a file open:", err)
	}
	if _, err := f.WriteString("still here"); err != nil {
		t.Error("the open file was cut off:", err)
	}
	f.Close()
	h, err := release(drive, 8*time.Second)
	if err != nil {
		t.Fatal("with nothing open:", err)
	}
	if _, err := os.ReadFile(name); err == nil {
		t.Error("the drive can still be used")
	}
	syscall.CloseHandle(h)
	if b, err := os.ReadFile(name); err != nil || string(b) != "still here" {
		t.Error("afterwards:", string(b), err)
	}
}
