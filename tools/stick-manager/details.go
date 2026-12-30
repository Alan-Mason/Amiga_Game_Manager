package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What the games database knows about the games in the list. Its Amiga part is kept on this computer.

type savedEntry struct {
	Name, Platform, Overview, Year, Date, Maker, Genre string
	Votes                                              int
	Other                                              []string    `json:",omitempty"`
	Pics                                               [][3]string `json:",omitempty"`
}

func indexFile(home string) string { return filepath.Join(home, "details-1.json") }

func savedIndex(home string) *coverIndex {
	b, err := os.ReadFile(indexFile(home))
	if err != nil {
		return nil
	}
	var l []savedEntry
	if json.Unmarshal(b, &l) != nil || len(l) == 0 {
		return nil
	}
	var all []*entry
	for _, e := range l {
		all = append(all, &entry{e.Name, e.Platform, e.Overview, e.Year, e.Date, e.Maker, e.Genre, e.Votes, e.Other, e.Pics})
	}
	return newCoverIndex(all)
}

func saveIndex(home string, all []*entry) error {
	var l []savedEntry
	for _, e := range all {
		s := savedEntry{e.name, e.platform, e.overview, e.year, e.date, e.maker, e.genre, e.votes, e.other, nil}
		for _, p := range e.pics {
			if slices.Contains(pictureKinds, p[0]) {
				s.Pics = append(s.Pics, p)
			}
		}
		l = append(l, s)
	}
	b, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return replaceFile(indexFile(home), b)
}

func replaceFile(path string, b []byte) error {
	if err := os.WriteFile(path+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

func (c *CoverState) fail(err error) {
	if errors.Is(err, errStopped) {
		c.Stopped = true
	} else {
		c.Error = "The games database could not be fetched: " + plainError(err)
	}
}

// freshIndex downloads the games database if there is none here, or only one of over a month old.
func freshIndex(home string, tell func(func(*CoverState)), stop func() bool) (*coverIndex, error) {
	step := func(s string) { tell(func(c *CoverState) { c.Step, c.Done, c.All = s, 0, 0 }) }
	i, err := os.Stat(indexFile(home))
	old := err == nil
	if old && time.Since(i.ModTime()) < 30*24*time.Hour {
		step("Reading the games database")
		if x := savedIndex(home); x != nil {
			return x, nil
		}
		old = false
	}
	data := filepath.Join(home, "Metadata.zip")
	defer os.Remove(data)
	step("Downloading the games database (about 110 MB, once a month at most)")
	err = fetchData(data, tell, stop)
	if err == nil {
		step("Reading the games database")
		var all []*entry
		if all, err = readCoverData(data, stop); err == nil {
			if err = saveIndex(home, all); err == nil {
				return newCoverIndex(all), nil
			}
		}
	}
	if old && !errors.Is(err, errStopped) {
		if x := savedIndex(home); x != nil {
			return x, nil // better an old one than none
		}
	}
	return nil, err
}

func (x *coverIndex) of(g *Game) *entry {
	if x == nil {
		return nil
	}
	listed := ""
	if g.Type == "whd" {
		listed = g.Name
	}
	return x.find(g.File, listed)
}

// addDetails fills in what the file names don't say.
func addDetails(games []*Game, x *coverIndex) {
	if x == nil {
		return
	}
	for _, g := range games {
		e := x.of(g)
		g.Known, g.Genres = e != nil, nil
		if e == nil {
			continue
		}
		for _, s := range strings.Split(e.genre, ";") {
			if s = strings.TrimSpace(s); s != "" {
				g.Genres = append(g.Genres, s)
			}
		}
		if g.Year == 0 && len(e.when()) >= 4 {
			w := e.when()
			g.Year = atoi(w[len(w)-4:])
		}
		if g.Maker == "" {
			g.Maker = e.maker
		}
	}
}

func atoi(s string) (n int) {
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return
}

// shots: the cover, up to four pictures of the game itself, and its title
func (e *entry) shots() (l []string) {
	add := func(p string) {
		if p != "" && !slices.Contains(l, p) {
			l = append(l, p)
		}
	}
	add(e.pictureOf(pictureKinds[:3]))
	n := 0
	for _, p := range e.pics {
		if p[0] == pictureKinds[4] && pictureName.MatchString(p[2]) && n < 4 {
			add(p[2])
			n++
		}
	}
	add(e.pictureOf(pictureKinds[3:4]))
	return
}

func (a *App) entryOf(id string) *entry {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, g := range a.games {
		if g.ID == id {
			return a.index.of(g)
		}
	}
	return nil
}

func (a *App) info(id string) any {
	e := a.entryOf(id)
	if e == nil {
		return map[string]any{}
	}
	return map[string]any{"name": e.name, "when": e.when(), "maker": e.maker, "genre": strings.ReplaceAll(e.genre, ";", ","), "about": e.overview, "pics": len(e.shots())}
}

// servePicture gives a picture from the database's site, and keeps it for next time.
func (a *App) servePicture(w http.ResponseWriter, r *http.Request) {
	n := atoi(r.URL.Query().Get("n"))
	e := a.entryOf(r.URL.Query().Get("id"))
	if e == nil || n >= len(e.shots()) {
		http.NotFound(w, r)
		return
	}
	name := e.shots()[n]
	kept := filepath.Join(a.home, "pictures", name+"-large.jpg")
	b, err := os.ReadFile(kept)
	if err != nil {
		if b, err = fetchPicture(name, 1000, 1300); err != nil {
			http.Error(w, "The picture could not be fetched.", http.StatusBadGateway)
			return
		}
		os.MkdirAll(filepath.Dir(kept), 0o700)
		replaceFile(kept, b)
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(b)
}

func (a *App) startDetails() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.idle(); err != nil {
		return err
	}
	a.stopWork.Store(false)
	a.covers, a.remove = CoverState{Kind: "details", Running: true}, RemoveState{}
	tell := func(f func(*CoverState)) { a.mu.Lock(); f(&a.covers); a.mu.Unlock() }
	go func() {
		x, err := freshIndex(a.home, tell, a.stopWork.Load)
		a.mu.Lock()
		defer a.mu.Unlock()
		if err != nil {
			a.covers.fail(err)
		} else {
			a.index = x
			a.games = copies(a.games)
			addDetails(a.games, x)
			for _, g := range a.games {
				if g.Known {
					a.covers.Notes++
				}
			}
			a.list++
		}
		a.covers.Running, a.covers.Finished = false, true
	}()
	return nil
}

// ---------- the list of last time ----------

type savedList struct {
	Sources []string
	Counts  map[string]int
	Games   []*Game
}

func (a *App) saveList(sources []string, counts map[string]int, games []*Game) {
	l := savedList{Sources: sources, Counts: counts}
	for _, g := range games {
		if g.Source >= 0 {
			l.Games = append(l.Games, g)
		}
	}
	if b, err := json.Marshal(l); err == nil {
		replaceFile(filepath.Join(a.home, "games.json"), b)
	}
}

// restore shows the list of last time. False if there is none for these folders.
func (a *App) restore() bool {
	b, err := os.ReadFile(filepath.Join(a.home, "games.json"))
	if err != nil {
		return false
	}
	var l savedList
	if json.Unmarshal(b, &l) != nil || len(l.Sources) == 0 || !slices.Equal(l.Sources, a.set.Sources) {
		return false
	}
	games, there, bare := withStick(l.Games, a.set.Stick, a.names(a.set.Stick))
	addDetails(games, a.index)
	a.mu.Lock()
	defer a.mu.Unlock()
	a.games, a.stick, a.noCover, a.counts = games, there, bare, l.Counts
	a.list++
	return true
}

func copies(l []*Game) (out []*Game) { // the page may be reading the old ones
	for _, g := range l {
		c := *g
		out = append(out, &c)
	}
	return
}

// names gives the proper names of games: from the stick, or as they were when a stick with the list was last in.
func (a *App) names(stick string) map[string]string {
	kept := filepath.Join(a.home, "names.json")
	m := listedNames(stick)
	if len(m) > 0 {
		if b, err := json.Marshal(m); err == nil {
			replaceFile(kept, b)
		}
	} else if b, err := os.ReadFile(kept); err != nil || json.Unmarshal(b, &m) != nil || m == nil {
		m = map[string]string{}
	}
	return m
}
