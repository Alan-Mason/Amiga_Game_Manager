package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

var mu sync.Mutex

func put(t *testing.T, path, body string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
func putZip(t *testing.T, path string, names ...string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, n := range names {
		w, _ := z.Create(n)
		w.Write([]byte("disk " + n))
	}
	z.Close()
	f.Close()
}

func TestScanAndCopy(t *testing.T) {
	src, stick := t.TempDir(), t.TempDir()
	put(t, src+"/whd/Alien_v1.0_AGA.lha", "one")
	put(t, src+"/more/Alien_v1.0_AGA.lha", "one") // the same again
	put(t, src+"/whd/Zool_v1.0.lha", "zool")
	put(t, src+"/whd/Old_v1.0.lzx", "x")
	putZip(t, src+"/adf/Turrican (1990)(RA)(Disk 1 of 2)[t].zip", "a.adf")
	putZip(t, src+"/adf/Turrican (1990)(RA)(Disk 1 of 2).zip", "b.adf")
	putZip(t, src+"/adf/Turrican (1990)(RA)(Disk 2 of 2).zip", "c.adf")
	putZip(t, src+"/adf/Set.zip", "1.adf", "2.adf", "readme.txt")
	putZip(t, src+"/adf/Not a game.zip", "readme.txt")
	putZip(t, src+"/adf/Half (1990)(X)(Disk 1 of 2).zip", "a.adf")
	put(t, src+"/adf/Broken.zip", "no zip")
	put(t, src+"/Games (AGA)/Banshee.adf", "banshee")
	put(t, stick+"/WHDLoad/sub/Zool_v1.0.lha", "another zool")

	var p Progress
	games, counts := scanSources([]string{src, filepath.Join(src, "adf"), t.TempDir()}, map[string]zipInfo{}, nil, func(f func(*Progress)) { mu.Lock(); f(&p); mu.Unlock() }, func() bool { return false })
	by := map[string]*Game{}
	for _, g := range games {
		by[g.File] = g
	}
	if len(games) != 7 || !slices.Equal(counts, []int{8, 0, 0}) || p.Ignored != 2 || len(p.Errors) != 1 {
		t.Fatalf("%d games, %v, %+v", len(games), counts, p)
	}
	tr := by["Turrican (1990)(RA)[t]"]
	if tr == nil || len(tr.Disks) != 2 || tr.Missing != nil || by["Set"].Count != 2 || len(by["Alien_v1.0_AGA"].Also) != 1 || len(by["Half (1990)(X)"].Missing) != 1 {
		t.Fatalf("%+v", by)
	}
	on, _ := readStick(stick, nil)
	jobs, skipped, problems := planCopy(games, stick, on)
	if len(jobs) != 7 || skipped != 0 || len(problems) != 1 || !strings.HasPrefix(problems[0], "Zool") {
		t.Fatal(jobs, skipped, problems)
	}
	var c CopyState
	runCopy(jobs, func(f func(*CopyState)) { f(&c) }, func() bool { return false })
	if c.Done != 7 || c.Problems != nil {
		t.Fatalf("%+v", c)
	}
	if b, _ := os.ReadFile(stick + "/WHDLoad/sub/Zool_v1.0.lha"); string(b) != "another zool" {
		t.Fatal("replaced a file")
	}
	if b, _ := os.ReadFile(stick + "/ADF/AGA/Banshee.adf"); string(b) != "banshee" {
		t.Fatal("the launcher would not see that Banshee needs AGA")
	}
	on, _ = readStick(stick, nil)
	markStick(games, on)
	if tr.Stick != "yes" || by["Zool_v1.0"].Stick != "other" {
		t.Fatal(tr.Stick, by["Zool_v1.0"].Stick)
	}
	if jobs, skipped, _ = planCopy(games, stick, on); len(jobs) != 0 || skipped != 8 {
		t.Fatal(jobs, skipped)
	}

	// what is only on the stick is listed as well, and covers are asked for by the name the launcher uses
	put(t, stick+"/ADF/Mine (Disk 1 of 2).adf", "1")
	put(t, stick+"/ADF/Mine (Disk 2 of 2).adf", "2")
	put(t, stick+"/Covers/mine.PNG", "x")
	all, there, bare := withStick(games, stick, nil)
	if len(all) != len(games)+2 || len(there) != 8 || bare != 8 { // Mine and the other Zool
		t.Fatal(len(all), len(games), len(there), bare)
	}
	for _, w := range wantCovers(stick, there) {
		if w.file == "Mine" && (w.pic || !w.notes) {
			t.Fatal(w)
		}
	}

	// stopping leaves nothing half copied
	n := 0
	if err := copyOne(job{src + "/whd/Zool_v1.0.lha", stick + "/ADF/new.lha", 4}, func(int64) {}, func() bool { n++; return n > 1 }); err != errStopped {
		t.Fatal(err)
	}
	if l, _ := filepath.Glob(stick + "/ADF/new*"); l != nil {
		t.Fatal(l)
	}
}

func TestOldSettingsMove(t *testing.T) {
	c := t.TempDir()
	put(t, filepath.Join(c, "A1200 Game Picker", "settings.json"), "old")
	put(t, filepath.Join(c, "Game Launcher Stick Manager", "settings.json"), "{}")
	home := settingsFolder(c)
	if _, err := os.Stat(filepath.Join(home, "settings.json")); err != nil || filepath.Base(home) != "Amiga Game Manager Companion" || settingsFolder(c) != home {
		t.Fatal(home, err)
	}
	if b, _ := os.ReadFile(filepath.Join(home, "settings.json")); string(b) != "{}" {
		t.Error("the older settings were taken")
	}
	for _, c := range []struct {
		dir, file string
		want      bool
	}{{"Launcher", "Game Launcher.adf", true}, {"Launcher", "Amiga Game Manager.adf", true}, {"AGM Data", "Amiga Game Manager.adf", true}, {"AGM Data", "Other.adf", false}, {"Other", "Amiga Game Manager.adf", false}} {
		s := t.TempDir()
		os.Mkdir(filepath.Join(s, c.dir), 0o755)
		put(t, filepath.Join(s, c.file), "")
		if hasLauncher(s) != c.want {
			t.Error(c)
		}
	}
}

func TestCopyError(t *testing.T) {
	for want, err := range map[string]error{
		"iCloud":       readError{&os.PathError{Op: "read", Path: "/x/Zool.lha", Err: syscall.ETIMEDOUT}},
		"your folder:": readError{&os.PathError{Op: "open", Path: "/x/Zool.lha", Err: syscall.ENOENT}},
		"the stick":    &os.PathError{Op: "write", Path: "/y/Zool.lha", Err: syscall.ETIMEDOUT},
	} {
		if got := copyError(err); !strings.Contains(got, want) {
			t.Errorf("%q: no %q in it", got, want)
		}
	}
	dir := t.TempDir()
	var jobs []job
	for i := range 6 {
		jobs = append(jobs, job{filepath.Join(dir, "gone"), filepath.Join(dir, "stick", strconv.Itoa(i)), 1})
	}
	var s CopyState
	runCopy(jobs, func(f func(*CopyState)) { f(&s) }, func() bool { return false })
	if len(s.Problems) != 5 || !strings.Contains(s.Error, "read from your folder") {
		t.Errorf("%+v", s)
	}
}
