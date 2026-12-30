//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

func listDrives() (l []Drive) {
	if runtime.GOOS != "darwin" {
		b, _ := os.ReadFile("/proc/self/mounts")
		return mountedDrives(string(b))
	}
	found, _ := filepath.Glob("/Volumes/*")
	for _, p := range found {
		if r, err := filepath.EvalSymlinks(p); err != nil || r == "/" { // the Mac's own disk is listed there too
			continue
		}
		l = append(l, Drive{Path: p, Name: filepath.Base(p), Removable: true})
	}
	return l
}

// plainMount gives back the spaces in Linux's list of what is mounted.
var plainMount = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

// mountedDrives: the disks and sticks in Linux's list of what is mounted, where desktops and people put them.
func mountedDrives(mounts string) (l []Drive) {
	for _, line := range strings.Split(mounts, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || !strings.HasPrefix(f[0], "/dev/") || strings.HasPrefix(f[0], "/dev/loop") {
			continue
		}
		p := plainMount.Replace(f[1])
		sticks := strings.HasPrefix(p, "/media/") || strings.HasPrefix(p, "/run/media/")
		if (sticks || strings.HasPrefix(p, "/mnt/")) && !slices.ContainsFunc(l, func(d Drive) bool { return d.Path == p }) {
			l = append(l, Drive{Path: p, Name: filepath.Base(p), Removable: sticks})
		}
	}
	return l
}

// diskID is different for each disk that is mounted.
func diskID(path string) string {
	var s syscall.Stat_t
	if syscall.Stat(path, &s) != nil {
		return ""
	}
	return fmt.Sprint(s.Dev)
}

func freeBytes(path string) (int64, bool) {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil {
		return 0, false
	}
	return int64(s.Bavail) * int64(s.Bsize), true
}

func openPage(url string) {
	if runtime.GOOS == "darwin" {
		exec.Command("open", url).Start()
		return
	}
	fmt.Println("Open this page:", url)
	exec.Command("xdg-open", url).Start()
}

func sayError(s string) {
	fmt.Fprintln(os.Stderr, s)
	if runtime.GOOS == "darwin" {
		exec.Command("osascript", "-e", "on run a", "-e", `display alert "Amiga Game Manager Companion" message (item 1 of a)`, "-e", "end run", s).Run()
	} else if exec.Command("zenity", "--error", "--no-markup", "--text", s).Run() != nil {
		exec.Command("kdialog", "--error", s).Run()
	}
}
