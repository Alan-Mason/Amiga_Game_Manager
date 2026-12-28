package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// settled waits until no scan is running, and gives the list.
func settled(t *testing.T, a *App) []*Game {
	t.Helper()
	for range 500 {
		a.mu.Lock()
		busy, l := a.progress.Running || a.progress.Quiet, a.games
		a.mu.Unlock()
		if !busy {
			return l
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the scan didn't end")
	return nil
}

func TestRememberedList(t *testing.T) {
	home, src, stick := t.TempDir(), t.TempDir(), t.TempDir()
	put(t, src+"/whd/Zool_v1.0.lha", "one")
	put(t, src+"/AGA/Alien (1991)(X).adf", "disk")
	a := newApp(home)
	a.set.Sources, a.set.Stick = []string{src}, stick
	a.save()
	a.scan()
	first := settled(t, a)
	if len(first) != 2 {
		t.Fatal(first)
	}
	for range 100 { // the list is saved just after the scan
		if _, err := os.Stat(filepath.Join(home, "games.json")); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	put(t, src+"/whd/Lemmings_v1.0.lha", "new")
	b := newApp(home)
	if !b.restore() || len(b.games) != 2 {
		t.Fatal("the list was not remembered")
	}
	for i, g := range b.games {
		if g.ID != first[i].ID || g.Sub != first[i].Sub {
			t.Errorf("%+v is not %+v", g, first[i])
		}
	}
	b.scanFor(true)
	if l := settled(t, b); len(l) != 3 {
		t.Error("the new game was not found", l)
	}

	c := newApp(home) // other folders: not the same list
	c.set.Sources = []string{src, stick}
	if c.restore() {
		t.Error("a list of other folders was used")
	}
	c.progress.Quiet = true
	c.scanFor(true)
	c.mu.Lock()
	c.endQuiet()
	c.mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	if settled(t, c); len(c.games) > 3 {
		t.Error("a stopped check changed the list")
	}
}

func TestDetails(t *testing.T) {
	home := t.TempDir()
	if savedIndex(home) != nil {
		t.Error("a database from nowhere")
	}
	shot := [3]string{pictureKinds[4], "", "shot.png"}
	err := saveIndex(home, []*entry{{name: "Zool", platform: "Commodore Amiga", date: "1992-05-03", maker: "Gremlin", genre: "Action; Platform", overview: "A ninja.", pics: [][3]string{shot, {"Something else", "", "x.png"}}}})
	if err != nil {
		t.Fatal(err)
	}
	x := savedIndex(home)
	l := []*Game{{File: "Zool_v1.0", Name: "Zool", Type: "whd"}, {File: "Zool (1993)(Other)", Type: "adf", Tags: Tags{Year: 1993, Maker: "Other"}}, {File: "Unknown_v1.0", Name: "Unknown", Type: "whd"}}
	addDetails(l, x)
	if g := l[0]; !g.Known || len(g.Genres) != 2 || g.Genres[1] != "Platform" || g.Year != 1992 || g.Maker != "Gremlin" {
		t.Errorf("%+v", g)
	}
	if g := l[1]; !g.Known || g.Year != 1993 || g.Maker != "Other" {
		t.Errorf("%+v", g)
	}
	if g := l[2]; g.Known || g.Genres != nil {
		t.Errorf("%+v", g)
	}
	if s := x.of(l[0]).shots(); len(s) != 1 || s[0] != "shot.png" {
		t.Error(s)
	}
}

func TestNamesWithoutStick(t *testing.T) {
	a, stick := newApp(t.TempDir()), t.TempDir()
	if m := a.names(""); m == nil || len(m) != 0 {
		t.Error(m)
	}
	put(t, stick+"/THEA1200/whdboot/game-data/whdload_db.xml", `<game filename="1000Miglia_v1.2"><name>1000 Miglia</name></game>`)
	for _, s := range []string{stick, "", filepath.Join(stick, "gone")} {
		if a.names(s)["1000miglia_v1.2"] != "1000 Miglia" {
			t.Error(s, a.names(s))
		}
	}
}

func TestCopyWithCovers(t *testing.T) {
	for _, covers := range []bool{true, false} {
		home, src, stick := t.TempDir(), t.TempDir(), t.TempDir()
		put(t, src+"/Zool_v1.0.lha", "one")
		put(t, src+"/Alien (1991)(X)(Disk 1 of 2).adf", "disk1")
		put(t, src+"/Alien (1991)(X)(Disk 2 of 2).adf", "disk2")
		put(t, stick+"/WHDLoad/Lemmings_v1.0.lha", "mine")
		var all []*entry // no pictures, so nothing comes from the internet
		for _, n := range []string{"Zool", "Alien", "Lemmings"} {
			all = append(all, &entry{name: n, platform: "Commodore Amiga", year: "1992", overview: "Good."})
		}
		if err := saveIndex(home, all); err != nil {
			t.Fatal(err)
		}
		a := newApp(home)
		a.set.Sources, a.set.Stick = []string{src}, stick
		a.scan()
		var ids []string
		for _, g := range settled(t, a) {
			ids = append(ids, g.ID)
		}
		if err := a.startCopy(ids, covers); err != nil {
			t.Fatal(err)
		}
		for range 500 {
			a.mu.Lock()
			done := a.copy.Finished && !a.covers.Running
			a.mu.Unlock()
			if done {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if a.copy.Done != 3 || a.covers.After != covers || a.covers.Finished != covers || a.covers.Error != "" || newApp(home).set.NoCovers == covers {
			t.Errorf("%v %+v %+v", covers, a.copy, a.covers)
		}
		notes := fileNames(filepath.Join(stick, "Covers"))
		n := 0
		for f := range notes {
			if filepath.Ext(f) == ".nfo" {
				n++
			}
		}
		if covers && (n != 2 || notes["lemmings_v1.0.nfo"]) || !covers && n != 0 { // only for the copied games
			t.Error(covers, notes)
		}
	}
}
