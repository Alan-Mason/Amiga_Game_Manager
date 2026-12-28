//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

func listDrives() (l []Drive) {
	pattern := "/Volumes/*"
	if runtime.GOOS != "darwin" {
		pattern = "/media/*/*"
	}
	found, _ := filepath.Glob(pattern)
	for _, p := range found {
		if r, err := filepath.EvalSymlinks(p); err != nil || r == "/" { // the Mac's own disk is listed there too
			continue
		}
		l = append(l, Drive{Path: p, Name: filepath.Base(p), Removable: true})
	}
	return l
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
	}
}
