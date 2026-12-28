//go:build !windows

package main

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

// The Mac's own folder window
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
		return nil, errors.New("no folder window here")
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
	l := []string{}
	for _, p := range strings.Split(string(out), "\n") {
		if p = strings.TrimSpace(p); p != "" {
			l = append(l, p)
		}
	}
	return l, nil
}
