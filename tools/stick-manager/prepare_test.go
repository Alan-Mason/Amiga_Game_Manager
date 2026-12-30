package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// preparer gives a program with a made-up stick, GitHub and Retro Games
func preparer(t *testing.T) (*App, string, *int) {
	stick := t.TempDir()
	s := &site{tag: "v0.27", stick: "0.27", companion: "0.15"}
	s.start(t)
	s.pack("thea1200_system.hdf", "ours", "Amiga Game Manager.adf", "disk", "AGM Data/launcher", program("0.27"), "READ ME.txt", "read", "WHDLoad/Put games here.txt", "x")
	p := &site{}
	p.pack("THEA1200/whdboot/WHDLoad", "whd", "THEA1200/Kickstarts/kick", "rom", "THEA1200/version.txt", "1.0.0")
	asked := new(int)
	w := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { *asked++; w.Write(p.zip) }))
	u, sum, of, format := packageURL, packageSum, stickOf, formatOf
	packageURL, packageSum = w.URL, p.sum
	stickOf = func(p string) string {
		if inside(p, stick) {
			return stick
		}
		return ""
	}
	formatOf = func(string) string { return "exFAT" }
	t.Cleanup(func() { w.Close(); packageURL, packageSum, stickOf, formatOf = u, sum, of, format })
	a := newApp(t.TempDir())
	a.set.Stick = stick
	return a, stick, asked
}

func TestPrepare(t *testing.T) {
	a, stick, asked := preparer(t)
	os.Mkdir(filepath.Join(stick, "System Volume Information"), 0o755)
	put(t, filepath.Join(stick, "WHDLoad", "Zool.lha"), "game")
	if !canPrepare(stick) || emptyStick(stick) {
		t.Error("the button")
	}
	v, err := a.prepareStick()
	if err != nil || v != "0.27" || a.working() {
		t.Fatal(v, err)
	}
	m := contents(t, stick)
	if len(m) != 9 || m["WHDLoad/Zool.lha"] != "game" || m["THEA1200/Kickstarts/kick"] != "rom" || m["thea1200_system.hdf"] != "ours" || !isDir(filepath.Join(stick, "AGM Data")) {
		t.Error(m)
	}
	if !hasLauncher(stick) || !hasPackage(stick) || canPrepare(stick) {
		t.Error("not seen as ready")
	}
	if _, err := a.prepareStick(); err == nil || *asked != 1 {
		t.Error("a second time:", err, *asked)
	}
}

func TestPrepareStoppedHalfway(t *testing.T) {
	a, stick, asked := preparer(t)
	put(t, filepath.Join(stick, "THEA1200", "Kickstarts", "kick"), "rom") // the same files as in the download
	put(t, filepath.Join(stick, "AGM Data", "launcher"), program("0.27"))
	if _, err := a.prepareStick(); err != nil || *asked != 1 || len(contents(t, stick)) != 8 {
		t.Error(err, *asked, contents(t, stick))
	}
}

func TestPrepareKeepsPackage(t *testing.T) {
	a, stick, asked := preparer(t)
	put(t, filepath.Join(stick, "THEA1200", "Kickstarts", "kick"), "their own")
	put(t, filepath.Join(stick, "THEA1200", "whdboot", "WHDLoad"), "newer")
	if _, err := a.prepareStick(); err != nil || *asked != 0 || contents(t, stick)["THEA1200/whdboot/WHDLoad"] != "newer" {
		t.Error(err, *asked)
	}
}

func TestPrepareRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		do   func(a *App, stick string)
		want string
	}{
		"own Workbench":    {func(a *App, s string) { put(t, filepath.Join(s, "thea1200_system.hdf"), "mine") }, "another Workbench"},
		"own file":         {func(a *App, s string) { put(t, filepath.Join(s, "READ ME.txt"), "mine") }, "called READ ME.txt"},
		"wrong checksum":   {func(a *App, s string) { packageSum = strings.Repeat("0", 64) }, "nothing was changed"},
		"package gone":     {func(a *App, s string) { packageURL = releasePage + "none" }, "retrogames.biz"},
		"NTFS":             {func(a *App, s string) { formatOf = func(string) string { return "NTFS" } }, "needs exFAT or FAT32"},
		"hard disk":        {func(a *App, s string) { stickOf = func(string) string { return "" } }, "isn't a USB stick"},
		"during a copy":    {func(a *App, s string) { a.copy.Running = true }, "Wait"},
		"release has none": {func(a *App, s string) { a.latest = &Release{tag: "v0.27", stick: "0.27"} }, "can't be checked"},
		"folder on it": {func(a *App, s string) {
			put(t, filepath.Join(s, "Sub", "x"), "x")
			a.set.Stick = filepath.Join(s, "Sub")
		}, "the stick itself"},
	} {
		t.Run(name, func(t *testing.T) {
			a, stick, _ := preparer(t)
			c.do(a, stick)
			before := contents(t, stick)
			_, err := a.prepareStick()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Error(err)
			}
			if after := contents(t, stick); len(after) != len(before) || after["READ ME.txt"] != before["READ ME.txt"] || after["thea1200_system.hdf"] != before["thea1200_system.hdf"] {
				t.Error("the stick was changed:", after)
			}
			if a.preparing {
				t.Error("still preparing")
			}
		})
	}
}

func TestFormatOfTestDrive(t *testing.T) { // on a drive made for it, see test/eject.py
	d := os.Getenv("STICKMANAGER_TESTDRIVE")
	if d == "" {
		t.Skip("no test drive")
	}
	if f := stickFormat(d); f != "FAT32" || wrongFormat(f) {
		t.Error(f)
	}
}

func TestWrongFormat(t *testing.T) {
	for f, want := range map[string]bool{"NTFS": true, "ntfs3": true, "ext4": true, "APFS": true, "Journaled HFS+": true, "exFAT": false, "FAT32": false, "vfat": false, "MS-DOS FAT32": false, "exfat": false, "fuseblk": false, "": false} {
		if wrongFormat(f) != want {
			t.Error(f)
		}
	}
}
