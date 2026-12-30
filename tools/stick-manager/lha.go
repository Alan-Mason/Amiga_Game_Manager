package main

import (
	"encoding/binary"
	"io"
	"os"
	"strings"
)

// lhaNames gives the names of the files in an .lha, with their folders, to yield until that gives false. It reads only the headers.
// This is lha_next in launcher.c: keep them alike.
func lhaNames(r io.ReaderAt, yield func(string) bool) {
	buf, from, have := make([]byte, 1<<16), int64(0), 0 // small files are read in one go, which matters on a network drive
	for at := int64(0); ; {
		if at+4096 > from+int64(have) && (have == 0 || have == len(buf)) || at < from {
			from = at
			have, _ = r.ReadAt(buf, at)
		}
		if at-from+24 > int64(have) {
			return
		}
		h := buf[at-from : min(at-from+4096, int64(have))]
		if h[0] == 0 || h[2] != '-' || h[6] != '-' {
			return
		}
		size, ext := int64(binary.LittleEndian.Uint32(h[7:])), 0
		var name, dir string
		if h[20] == 2 {
			size += int64(binary.LittleEndian.Uint16(h))
			ext = 24
		} else {
			size += int64(h[0]) + 2
			if n := int(h[21]); 22+n < len(h) {
				name = string(h[22 : 22+n])
			}
			if h[20] == 1 {
				ext = int(h[0])
			}
		}
		for ext > 0 && ext+5 < len(h) {
			n := int(binary.LittleEndian.Uint16(h[ext:]))
			if n < 3 || ext+n > len(h) {
				break
			}
			switch s := strings.ReplaceAll(string(h[ext+3:ext+n]), "\xff", "/"); h[ext+2] {
			case 1:
				name = s
			case 2:
				dir = s
			}
			ext += n
		}
		name, _, _ = strings.Cut(name, "\x00") // a comment follows
		name = strings.ReplaceAll(name, `\`, "/")
		if dir != "" && !strings.HasSuffix(dir, "/") {
			dir += "/"
		}
		if !yield(dir+name) || size < 22 {
			return
		}
		at += size
	}
}

// onlyInstaller: WHDLoad's own site has packages that only install a game from its disks. They have the slave, but not the game.
// Such a file has an installer beside its slave, and there no folder data, first disk or program with the slave's name. This is only_installer in launcher.c: keep them alike.
func onlyInstaller(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false // copying it will say what is wrong
	}
	defer f.Close()
	dir, program, found := "", "", false
	lhaNames(f, func(n string) bool {
		if ending(n, ".slave") {
			dir, program, found = n[:strings.LastIndexByte(n, '/')+1], n[:len(n)-6], true
		}
		return !found
	})
	if !found {
		return false
	}
	installer, game := false, false
	lhaNames(f, func(n string) bool {
		if !hasFold(n, dir) {
			return true
		}
		game = strings.EqualFold(n, program)
		n = strings.ToLower(n[len(dir):])
		game = game || strings.HasPrefix(n, "data/") || n == "disk.1"
		if !strings.Contains(n, "/") && !ending(n, ".info") && (n == "install" || strings.HasPrefix(n, "install-") || strings.HasPrefix(n, "install_") || ending(n, ".islave")) {
			installer = true
		}
		return !game
	})
	return installer && !game
}
