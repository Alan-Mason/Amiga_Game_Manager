package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var ourSum string // the checksum of the made-up release

// preparer gives a program with a made-up stick, GitHub and Retro Games
func preparer(t *testing.T) (*App, string, *int) {
	stick := t.TempDir()
	s := &site{tag: "v0.27", stick: "0.27", companion: "0.15"}
	s.start(t)
	s.pack("thea1200_system.hdf", "ours", "Amiga Game Manager.adf", "disk", "AGM Data/launcher", program("0.27"), "READ ME.txt", "read", "WHDLoad/Put games here.txt", "x")
	ourSum = s.sum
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

func TestPrepareBesideOwnWorkbench(t *testing.T) {
	for _, name := range []string{"thea1200_system.hdf", "thea1200_system.uae", "thea1200_system.vhd"} {
		a, stick, _ := preparer(t)
		put(t, filepath.Join(stick, name), "mine")
		put(t, filepath.Join(stick, "READ ME.txt"), "my own text")
		if !ownWorkbench(stick) {
			t.Error("not seen:", name)
		}
		_, err := a.prepareStick()
		m := contents(t, stick)
		if err != nil || m[name] != "mine" || m["READ ME.txt"] != "my own text" || m["Amiga Game Manager.adf"] != "disk" {
			t.Error(name, err, m)
		}
		if n := len(m); n != 8 { // 3 of the package, 3 of ours, 2 of their own: not the other system file
			t.Error(n, m)
		}
	}
	stick := t.TempDir()
	put(t, filepath.Join(stick, "thea1200_system.uae"), "; Starts the game launcher when")
	if ownWorkbench(stick) {
		t.Error("ours is taken for someone's own")
	}
}

// a starter that another version left behind is ours: no warning, and nothing in the way
func TestPrepareBesideOldStarter(t *testing.T) {
	a, stick, _ := preparer(t)
	old := strings.Repeat("\x00", 1000) + "LauncherStart"
	old += strings.Repeat("\x00", 2<<20-len(old))
	put(t, filepath.Join(stick, "thea1200_system.hdf"), old)
	if ownWorkbench(stick) {
		t.Error("ours is taken for someone's own")
	}
	if _, err := a.prepareStick(); err != nil || contents(t, stick)["thea1200_system.hdf"] != old {
		t.Error(err)
	}
	put(t, filepath.Join(stick, "thea1200_system.hdf"), strings.Repeat("x", 2<<20))
	if !ownWorkbench(stick) {
		t.Error("a drive of the same size is taken for ours")
	}
}

// someone unzipped ours over a Workbench that the THEA1200 made, and removed the rest again
func TestPrepareBesideBoth(t *testing.T) {
	a, stick, _ := preparer(t)
	put(t, filepath.Join(stick, "thea1200_system.vhd"), "mine")
	put(t, filepath.Join(stick, "thea1200_work.vhd"), "my work")
	put(t, filepath.Join(stick, "thea1200_system.uae"), "; Starts the game launcher when")
	_, err := a.prepareStick()
	m := contents(t, stick)
	if err != nil || m["thea1200_system.vhd"] != "mine" || m["thea1200_work.vhd"] != "my work" || m["thea1200_system.hdf"] != "" {
		t.Error(err, m)
	}
}

func TestReleasedStarters(t *testing.T) { // STICKMANAGER_STARTERS: a folder with a folder for each release
	l, _ := filepath.Glob(filepath.Join(os.Getenv("STICKMANAGER_STARTERS"), "v*"))
	for _, d := range l {
		if ownWorkbench(d) {
			t.Error(d)
		}
		t.Log("known:", filepath.Base(d))
	}
}

func TestPrepareWithTestZip(t *testing.T) {
	a, stick, _ := preparer(t)
	s := &site{}
	s.pack("Amiga Game Manager.adf", "disk", "thea1200_system.hdf", "ours", "AGM Data/launcher", program("0.27-test-4"))
	testZip = s.zip
	defer func() { testZip = nil }()
	put(t, filepath.Join(stick, "thea1200_system.hdf"), "mine")
	v, err := a.prepareStick()
	if err != nil || v != "0.27-test-4" || stickVersion(stick) != v || contents(t, stick)["thea1200_system.hdf"] != "mine" {
		t.Error(v, err)
	}
	put(t, filepath.Join(stick, "AGM Data", "launcher"), program("0.26"))
	if a.checkUpdates(); a.updates()["stick"] != v {
		t.Error("not offered:", a.updates())
	}
	if n, err := a.updateStick(); err != nil || n != v || stickVersion(stick) != v {
		t.Error(n, err)
	}
}

func TestPrepareRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		do   func(a *App, stick string)
		want string
	}{
		"own Workbench": {func(a *App, s string) {
			put(t, filepath.Join(s, "thea1200_system.hdf"), "mine")
			a.latest = &Release{tag: "v0.27", stick: "0.26.1", sum: ourSum}
		}, "0.27 or later"},
		"own file": {func(a *App, s string) {
			put(t, filepath.Join(s, "Amiga Game Manager.adf"), "mine")
			os.Mkdir(filepath.Join(s, "Sub"), 0o755)
		}, "called Amiga Game Manager.adf"},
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
