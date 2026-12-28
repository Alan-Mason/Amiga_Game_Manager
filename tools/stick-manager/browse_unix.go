//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// linuxBrowse shows the folder window of the desktop. While the page is in the browser, zenity can do it, which comes
// with GNOME and others, or kdialog, which comes with KDE.
func linuxBrowse(title, button string, several bool) ([]string, error) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil, errors.New("no desktop here")
	}
	start := "/"
	if h, err := os.UserHomeDir(); several && err == nil {
		start = h
	} else if d := listDrives(); len(d) > 0 {
		start = filepath.Dir(d[0].Path)
	}
	if l, ok := windowBrowse(title, button, start, several); ok {
		return l, nil
	}
	z := []string{"--file-selection", "--directory", "--title", title, "--filename", strings.TrimSuffix(start, "/") + "/", "--separator", "\n"}
	k := []string{"--title", title, "--getexistingdirectory", start}
	if several {
		z = append(z, "--multiple")
	}
	cmds := [][]string{append([]string{"zenity"}, z...), append([]string{"kdialog"}, k...)}
	if strings.Contains(os.Getenv("XDG_CURRENT_DESKTOP"), "KDE") {
		slices.Reverse(cmds)
	}
	for _, c := range cmds {
		if _, err := exec.LookPath(c[0]); err != nil {
			continue
		}
		out, err := exec.Command(c[0], c[1:]...).Output()
		var e *exec.ExitError
		if errors.As(err, &e) && e.ExitCode() == 1 { // Cancel
			return []string{}, nil
		}
		if err == nil {
			return lines(out), nil
		}
	}
	return nil, errors.New("no folder window here") // the page has one of its own
}

func lines(out []byte) []string {
	l := []string{}
	for _, p := range strings.Split(string(out), "\n") {
		if p = strings.TrimSpace(p); p != "" {
			l = append(l, p)
		}
	}
	return l
}

// The Mac's own folder window, for when the page is in the browser
const macBrowse = `on run a
	activate
	if item 3 of a is "yes" then
		set l to choose folder with prompt (item 1 of a) with multiple selections allowed
	else
		set l to {choose folder with prompt (item 1 of a) default location (POSIX file "/Volumes")}
	end if
	set o to ""
	repeat with f in l
		set o to o & POSIX path of f & linefeed
	end repeat
	return o
end run`

func browse(title, button string, several bool) ([]string, error) {
	if runtime.GOOS != "darwin" {
		return linuxBrowse(title, button, several)
	}
	start := "/Volumes"
	if several {
		start = "" // where the Mac was last time
	}
	if l, ok := windowBrowse(title, button, start, several); ok {
		return l, nil
	}
	many := "no"
	if several {
		many = "yes"
	}
	out, err := exec.Command("osascript", "-e", macBrowse, title, button, many).Output()
	if err != nil {
		var e *exec.ExitError
		if errors.As(err, &e) && strings.Contains(string(e.Stderr), "-128") { // Cancel
			return []string{}, nil
		}
		return nil, err
	}
	return lines(out), nil
}
