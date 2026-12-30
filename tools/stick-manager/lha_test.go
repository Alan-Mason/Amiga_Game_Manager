package main

import (
	"encoding/binary"
	"testing"
)

// lha makes an archive of empty files, with headers of the given level. The ones on whdload.de have level 0 to 2.
func lha(level byte, names ...string) string {
	var out []byte
	for _, n := range names {
		dir, base := "", n
		for i := range n {
			if n[i] == '/' && level > 0 {
				dir, base = n[:i+1], n[i+1:]
			}
		}
		d := []byte(dir)
		for i := range d {
			if d[i] == '/' {
				d[i] = 0xff
			}
		}
		part := func(kind byte, b []byte) []byte {
			return append(append(binary.LittleEndian.AppendUint16(nil, uint16(len(b)+3)), kind), b...)
		}
		h := make([]byte, 21)
		copy(h[2:], "-lh0-")
		h[20] = level
		if level == 2 {
			h = append(h, 0, 0, 'A')
			h = append(append(append(h, part(1, []byte(base))...), part(2, d)...), 0, 0)
			binary.LittleEndian.PutUint16(h, uint16(len(h)))
		} else {
			h = append(append(append(h, byte(len(base))), base...), 0, 0)
			if level == 1 {
				h = append(h, 'A', 0, 0)
				x := part(2, d)
				h[0] = byte(len(h) - 2)
				binary.LittleEndian.PutUint16(h[len(h)-2:], uint16(len(x)))
				h = append(append(h, x[2:]...), 0, 0)
				binary.LittleEndian.PutUint32(h[7:], uint32(len(x)))
			} else {
				h[0] = byte(len(h) - 2)
			}
		}
		out = append(out, h...)
	}
	return string(append(out, 0))
}

func TestOnlyInstaller(t *testing.T) {
	src := t.TempDir()
	for name, c := range map[string]struct {
		files []string
		want  bool
	}{
		"package":     {[]string{"XHd.info", "XHd/disk.3", "XHd/Install", "XHd/Install.info", "XHd/X.Slave", "XHd/src/a.asm"}, true},
		"other name":  {[]string{"XHd/Install-X", "XHd/X.slave"}, true},
		"two of them": {[]string{"XHd/Install_AGA", "XHd/X.slave"}, true},
		"imager":      {[]string{"XHd/X.slave", "XHd/X.ISlave"}, true},
		"no folder":   {[]string{"Install", "X.slave"}, true},
		"installed":   {[]string{"X/X.slave", "X/X.info", "X/data/a"}, false},
		"one file":    {[]string{"X/X.slave", "X/X"}, false},
		"both":        {[]string{"X/Install", "X/X.slave", "X/data/a"}, false},
		"both, disk":  {[]string{"X/Install", "X/Disk.1", "X/X.slave"}, false},
		"program":     {[]string{"X/Install", "X/X", "X/X.slave"}, false},
		"only icon":   {[]string{"X/Install.info", "X/X.slave"}, false},
		"game's file": {[]string{"X/X.slave", "X/files/Install"}, false},
		"no slave":    {[]string{"X/Install"}, false},
	} {
		for level := range byte(3) {
			f := src + "/x.lha"
			put(t, f, lha(level, c.files...))
			if got := onlyInstaller(f); got != c.want {
				t.Errorf("%s, level %d: %v", name, level, got)
			}
		}
	}
	put(t, src+"/x.lha", "no archive at all, but long enough to look like one")
	if onlyInstaller(src+"/x.lha") || onlyInstaller(src+"/none.lha") {
		t.Error("a broken file")
	}
}

func TestInstallerInList(t *testing.T) {
	src, stick := t.TempDir(), t.TempDir()
	pack, game := lha(2, "XHd/Install", "XHd/X.slave"), lha(2, "Y/Y.slave", "Y/data/a")
	put(t, src+"/X.lha", pack)
	put(t, src+"/Y_v1.0.lha", game)
	put(t, stick+"/WHDLoad/Z.lha", pack)
	a := newApp(t.TempDir())
	a.set.Sources, a.set.Stick = []string{src}, stick
	for range 2 { // the second time it is remembered
		a.scan()
		l := settled(t, a)
		if len(l) != 3 || !l[0].Empty || l[1].Empty || !l[2].Empty || a.progress.Ignored != 0 {
			t.Fatalf("%+v", l)
		}
	}
}
