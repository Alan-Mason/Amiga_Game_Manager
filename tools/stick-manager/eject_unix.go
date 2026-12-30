//go:build !windows

package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// stickDrive gives the place where the stick with this folder is mounted, or "" when the folder is on another kind of disk.
func stickDrive(path string) (at string) {
	for _, d := range listDrives() {
		if d.Removable && inside(path, d.Path) && len(d.Path) > len(at) {
			at = d.Path
		}
	}
	if at != "" && runtime.GOOS == "linux" {
		b, _ := os.ReadFile("/proc/self/mounts")
		if dev := deviceAt(string(b), at); dev == "" || !pluggable(diskOf(dev)) {
			return ""
		}
	}
	return at
}

// tool runs a program of the system and gives what it said.
func tool(name string, args ...string) (string, error) {
	c, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(c, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C") // the words are looked at below
	b, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(b)), err
}

func toolError(said string, err error) error {
	low := strings.ToLower(said)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return bad{"This system has no udisks, which is needed to eject the stick here. Eject it in your file manager."}
	case strings.Contains(low, "busy") || strings.Contains(low, "dissent") || strings.Contains(low, "in use") || strings.Contains(low, "at least one volume could not be unmounted"):
		return bad{inUse}
	case said == "":
		said = err.Error()
	}
	return bad{"The stick could not be ejected: " + said}
}

func eject(at string) error {
	if runtime.GOOS == "darwin" {
		if said, err := tool("diskutil", "info", at); err != nil || !macStick(said) {
			return bad{"This isn't a USB stick, so it can't be ejected here."}
		}
		return tryFor(ejectWait, func() error { // diskutil can wait longer than that by itself, and then this tries once
			if said, err := tool("diskutil", "eject", at); err != nil {
				return toolError(said, err)
			}
			return nil
		})
	}
	b, _ := os.ReadFile("/proc/self/mounts")
	dev := deviceAt(string(b), at)
	if dev == "" {
		return bad{"The stick isn't there. Put it in, or choose it again."}
	}
	if _, err := exec.LookPath("udisksctl"); err != nil {
		return toolError("", exec.ErrNotFound)
	}
	for _, d := range mountedParts(string(b), dev) {
		err := tryFor(ejectWait, func() error {
			if said, err := tool("udisksctl", "unmount", "--no-user-interaction", "-b", d); err != nil {
				return toolError(said, err)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	// Everything is written now, so the stick is safe to take out. Turning it off as well is what file managers do; not every stick can.
	tool("udisksctl", "power-off", "--no-user-interaction", "-b", dev)
	return nil
}

// macStick reads the answer of "diskutil info": only disks that can be taken out are ejected, not a second disk in the Mac.
func macStick(info string) bool {
	for _, line := range strings.Split(info, "\n") {
		k, v, _ := strings.Cut(line, ":")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "Device Location" && v == "External" || k == "Removable Media" && v == "Removable" {
			return true
		}
	}
	return false
}

// deviceAt gives the device that is mounted at a place on Linux, such as /dev/sdb1.
func deviceAt(mounts, at string) (dev string) {
	for _, line := range strings.Split(mounts, "\n") {
		if f := strings.Fields(line); len(f) > 2 && strings.HasPrefix(f[0], "/dev/") && plainMount.Replace(f[1]) == at {
			dev = f[0] // the last one is on top
		}
	}
	return
}

// diskOf gives the folder of the whole disk in /sys, for the disk or a part of it.
func diskOf(dev string) string {
	if p, err := filepath.EvalSymlinks(dev); err == nil {
		dev = p
	}
	p, err := filepath.EvalSymlinks("/sys/class/block/" + filepath.Base(dev))
	if err != nil {
		return ""
	}
	if _, err := os.Stat(filepath.Join(p, "partition")); err == nil {
		p = filepath.Dir(p)
	}
	return p
}

// pluggable: a USB disk, an SD card or anything else that Linux calls removable. disk is its folder in /sys.
func pluggable(disk string) bool {
	if disk == "" {
		return false
	}
	is := func(f, v string) bool {
		b, _ := os.ReadFile(filepath.Join(disk, f))
		return strings.TrimSpace(string(b)) == v
	}
	return is("removable", "1") || is("device/type", "SD") || strings.Contains(disk, "/usb")
}

// mountedParts gives everything mounted from the same disk as dev, dev first.
func mountedParts(mounts, dev string) []string {
	l, disk := []string{dev}, diskOf(dev)
	seen := map[string]bool{dev: true}
	for _, line := range strings.Split(mounts, "\n") {
		if f := strings.Fields(line); len(f) > 2 && strings.HasPrefix(f[0], "/dev/") && !seen[f[0]] && disk != "" && diskOf(f[0]) == disk {
			seen[f[0]] = true
			l = append(l, f[0])
		}
	}
	return l
}

// stickFormat gives how the stick is formatted, such as vfat, or "" when that isn't known.
func stickFormat(at string) string {
	if runtime.GOOS == "darwin" {
		said, _ := tool("diskutil", "info", at)
		return macFormat(said)
	}
	b, _ := os.ReadFile("/proc/self/mounts")
	return formatAt(string(b), at)
}

func macFormat(info string) string {
	for _, line := range strings.Split(info, "\n") {
		if k, v, _ := strings.Cut(line, ":"); strings.TrimSpace(k) == "File System Personality" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func formatAt(mounts, at string) (format string) {
	for _, line := range strings.Split(mounts, "\n") {
		if f := strings.Fields(line); len(f) > 2 && strings.HasPrefix(f[0], "/dev/") && plainMount.Replace(f[1]) == at {
			format = f[2] // the last one is on top
		}
	}
	return
}
