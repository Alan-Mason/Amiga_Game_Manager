package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func allFiles(t *testing.T, dir string) (l []string) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if !d.IsDir() {
			r, _ := filepath.Rel(dir, p)
			l = append(l, filepath.ToSlash(r))
		}
		return nil
	})
	return
}

func listOf(sources []string, stick string) []*Game {
	games, _ := scanSources(sources, map[string]zipInfo{}, nil, func(func(*Progress)) {}, func() bool { return false })
	games, _, _ = withStick(games, stick, nil)
	return games
}

func pickFiles(games []*Game, files ...string) (l []*Game) {
	for _, g := range games {
		if slices.Contains(files, g.File) && g.Stick == "yes" {
			l = append(l, g)
		}
	}
	return
}

func TestRemove(t *testing.T) {
	src, stick := t.TempDir(), t.TempDir()
	both := func(name, body string) { put(t, src+"/"+filepath.Base(name), body); put(t, stick+"/"+name, body) }
	both("WHDLoad/Zool_v1.0.lha", "zool")
	put(t, stick+"/Demos/Zool_v1.0.lha", "zool") // the same again
	both("WHDLoad/Alien_v1.0.lha", "alien")
	both("ADF/Lotus (1990)(X)(Disk 1 of 2)[t].adf", "1t")
	both("ADF/Lotus (1990)(X)(Disk 1 of 2).adf", "1")
	both("ADF/Lotus (1990)(X)(Disk 2 of 2).adf", "2")
	put(t, stick+"/ADF/Mine.adf", "mine")
	put(t, stick+"/ADF/(Disk 1 of 2).adf", "odd")
	put(t, stick+"/WHDLoad/Notes.zip", "mine")
	put(t, stick+"/Covers/Zool_v1.0.jpg", "x")
	put(t, stick+"/Covers/zool_v1.0.NFO", "x")
	put(t, stick+"/Covers/Zool.jpg", "x")
	put(t, stick+"/ADF/Mine.png", "x")
	put(t, stick+"/AGM Data/Saved games/Zool_v1.0/1.uss", "x")
	put(t, stick+"/AGM Data/Saved disks/Mine/disk1.adf", "x")
	put(t, stick+"/AGM Data/Saved games/Alien_v1.0/1.uss", "x")
	put(t, stick+"/Covers/Zool_v1.0.screenshot1.jpg", "x")
	put(t, stick+"/Covers/Zool_v1.0.screenshot2.jpg", "x")
	put(t, stick+"/AGM Data/my games.txt", "favourite Zool_v1.0")
	before, mine := allFiles(t, stick), allFiles(t, src)

	run := func(saves bool, files ...string) (*removal, RemoveState, []string) {
		t.Helper()
		was := allFiles(t, stick)
		p, err := planRemoval(pickFiles(listOf([]string{src}, stick), files...), stick, nil)
		if err != nil {
			t.Fatal(files, err)
		}
		if !slices.Equal(was, allFiles(t, stick)) {
			t.Fatal("asking changed the stick")
		}
		var s RemoveState
		runRemoval(p, saves, func(f func(*RemoveState)) { f(&s) }, func() bool { return false })
		if !slices.Equal(mine, allFiles(t, src)) {
			t.Fatal("the user's folder changed")
		}
		is := allFiles(t, stick)
		var gone []string
		for _, f := range was {
			if !slices.Contains(is, f) {
				gone = append(gone, f)
			}
		}
		return p, s, gone
	}
	same := func(what string, got []string, want ...string) {
		t.Helper()
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: removed %q, not %q", what, got, want)
		}
	}
	p, s, gone := run(false, "Zool_v1.0")
	same("both copies and the cover, not the saves", gone, "WHDLoad/Zool_v1.0.lha", "Demos/Zool_v1.0.lha", "Covers/Zool_v1.0.jpg", "Covers/zool_v1.0.NFO", "Covers/Zool_v1.0.screenshot1.jpg", "Covers/Zool_v1.0.screenshot2.jpg")
	if !p.Games[0].Saves || p.Games[0].Only || s.Problems != nil || s.Bytes != 8 {
		t.Fatalf("%+v %+v", p.Games[0], s)
	}
	p, _, gone = run(false, "Lotus (1990)(X)[t]")
	same("a version that shares a disk", gone, "ADF/Lotus (1990)(X)(Disk 1 of 2)[t].adf")
	if p.Kept != 1 {
		t.Fatal(p.Kept)
	}
	p, _, gone = run(true, "Lotus (1990)(X)", "Mine")
	same("the last version, and a game that is only there", gone, "ADF/Lotus (1990)(X)(Disk 1 of 2).adf", "ADF/Lotus (1990)(X)(Disk 2 of 2).adf", "ADF/Mine.adf", "ADF/Mine.png", "AGM Data/Saved disks/Mine/disk1.adf")
	if p.Kept != 0 || len(p.Games) != 2 {
		t.Fatalf("%+v", p)
	}
	for _, g := range p.Games {
		if g.Only != (g.File == "Mine") {
			t.Fatalf("%+v", g)
		}
	}
	// the strangest name must not stand for all saved games
	for _, g := range listOf([]string{src}, stick) {
		if strings.HasPrefix(filepath.Base(g.Disks[0].Path), "(Disk") {
			p, err := planRemoval([]*Game{g}, stick, nil)
			if err != nil || p.Games[0].saves != nil {
				t.Fatal(p, err)
			}
		}
	}
	if len(before)-len(allFiles(t, stick)) != 12 {
		t.Fatal(allFiles(t, stick))
	}

	// a file that changed after the question stays, and so does what belongs to the game
	p, err := planRemoval(pickFiles(listOf(nil, stick), "Alien_v1.0"), stick, nil)
	if err != nil {
		t.Fatal(err)
	}
	os.Chtimes(stick+"/WHDLoad/Alien_v1.0.lha", time.Now(), time.Now().Add(-time.Hour))
	s = RemoveState{}
	was := allFiles(t, stick)
	runRemoval(p, true, func(f func(*RemoveState)) { f(&s) }, func() bool { return false })
	if s.Done != 0 || len(s.Problems) != 1 || !slices.Equal(was, allFiles(t, stick)) {
		t.Fatalf("%+v", s)
	}
	runRemoval(p, true, func(f func(*RemoveState)) { f(&s) }, func() bool { return true })
	if !s.Stopped {
		t.Fatal("didn't stop")
	}
	if _, err := planRemoval(nil, stick, nil); err == nil {
		t.Fatal("nothing to remove, but no error")
	}
}

// Links on the stick, or a stick that is the game folder under another name, must never lead to the user's own games.
func TestRemoveOnlyFromStick(t *testing.T) {
	src, stick := t.TempDir(), t.TempDir()
	put(t, src+"/Zool_v1.0.lha", "zool")
	try := func(what string) {
		t.Helper()
		games := pickFiles(listOf([]string{src}, stick), "Zool_v1.0")
		if len(games) != 1 {
			t.Fatal(what, "not listed")
		}
		if p, err := planRemoval(games, stick, nil); err == nil {
			t.Fatalf("%s: %+v", what, p)
		}
		if len(allFiles(t, src)) != 1 {
			t.Fatal(what)
		}
	}
	os.Mkdir(stick+"/WHDLoad", 0o755)
	if os.Link(src+"/Zool_v1.0.lha", stick+"/WHDLoad/Zool_v1.0.lha") == nil {
		try("the same file")
	}
	if runtime.GOOS == "windows" {
		return // making links needs special rights there
	}
	os.RemoveAll(stick + "/WHDLoad")
	os.Symlink(src, stick+"/WHDLoad")
	try("a linked folder")
	os.Remove(stick + "/WHDLoad")
	put(t, stick+"/WHDLoad/Zool_v1.0.lha", "zool")
	os.MkdirAll(stick+"/AGM Data/Saved games", 0o755)
	os.Symlink(src, stick+"/AGM Data/Saved games/Zool_v1.0")
	os.Symlink(src, stick+"/Covers")
	put(t, src+"/Zool_v1.0.jpg", "x")
	p, err := planRemoval(pickFiles(listOf([]string{src}, stick), "Zool_v1.0"), stick, nil)
	if err != nil || p.Games[0].saves != nil || p.Games[0].extras != nil {
		t.Fatal(p, err)
	}
}

func TestRemovalNeedsAnswer(t *testing.T) {
	stick := t.TempDir()
	put(t, stick+"/WHDLoad/Zool_v1.0.lha", "zool")
	a := &App{home: t.TempDir()}
	a.set.Stick = stick
	a.games = listOf(nil, stick)
	p, err := a.askRemoval([]string{a.games[0].ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"", "x"} {
		if a.startRemoval(key, false) == nil {
			t.Fatal("removed without the right key")
		}
	}
	a.set.Stick = t.TempDir()
	if a.startRemoval(p.Key, false) == nil {
		t.Fatal("removed from another stick")
	}
	a.set.Stick = stick
	if err := a.startRemoval(p.Key, false); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		a.mu.Lock()
		done := a.remove.Finished
		a.mu.Unlock()
		if done {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.remove.Finished || a.remove.Done != 1 || len(a.games) != 0 || len(allFiles(t, stick)) != 0 {
		t.Fatalf("%+v %d", a.remove, len(a.games))
	}
}
