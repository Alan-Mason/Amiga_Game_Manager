package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

// Removing games from the stick. First planRemoval looks at what would go, and changes nothing: the page shows that and asks.
// Then runRemoval deletes exactly those files, and checks each one again just before. Nothing outside the stick is ever deleted.

type RemoveState struct {
	Running  bool     `json:"running"`
	Finished bool     `json:"finished"`
	Stopped  bool     `json:"stopped"`
	Error    string   `json:"error,omitempty"`
	Games    int      `json:"games"`
	Done     int      `json:"done"`
	Bytes    int64    `json:"bytes"` // room that came free
	Current  string   `json:"current"`
	Problems []string `json:"problems,omitempty"`
}

type stickFile struct {
	path string
	info os.FileInfo // as it was when the page asked
}

type leaving struct {
	Name  string `json:"name"`
	File  string `json:"file"`
	Only  bool   `json:"only"`  // in none of the user's folders
	Saves bool   `json:"saves"` // Amiga Game Manager has saved games for it

	files, extras []stickFile // extras: the cover, screenshots and description
	saves         []string    // folders
}

type removal struct {
	Key   string     `json:"key"`
	Games []*leaving `json:"games"`
	Bytes int64      `json:"bytes"`
	Kept  int        `json:"kept"` // disks that stay, because another game on the stick needs them

	stick string
}

// plainPath: is everything between the stick and this file a normal folder? A link could lead to the user's own games.
func plainPath(stick, path string) bool {
	rel, err := filepath.Rel(stick, path)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return false
	}
	for d := filepath.Dir(rel); d != "."; d = filepath.Dir(d) {
		if i, err := os.Lstat(filepath.Join(stick, d)); err != nil || !i.IsDir() {
			return false
		}
	}
	return true
}

// planRemoval finds the files on the stick of the chosen games, which come from the list on the page.
func planRemoval(chosen []*Game, stick string, names map[string]string) (*removal, error) {
	paths, firsts, keys := map[string]bool{}, map[string]bool{}, map[string]bool{}
	source := map[string][]string{} // disk -> the same file in the user's folders
	for _, g := range chosen {
		if g.Source < 0 {
			paths[g.Disks[0].Path] = true
			continue
		}
		firsts[diskKey(g.Disks[0])] = true
		for _, d := range g.Disks {
			k := diskKey(d)
			keys[k] = true
			source[k] = append(source[k], d.Path)
			for _, o := range g.Also {
				source[k] = append(source[k], filepath.Join(o, filepath.Base(d.Path)))
			}
		}
	}
	// A game's first disk is always its own. The others can be shared with another version of the game.
	_, there := readStick(stick, names)
	var off []*Game
	needed, stay, pictured := map[string]bool{}, map[string]bool{}, map[string]bool{} // what the other games on the stick use
	for _, g := range there {
		if paths[g.Disks[0].Path] || firsts[diskKey(g.Disks[0])] || !slices.ContainsFunc(g.Disks, func(d Disk) bool { return !keys[diskKey(d)] }) {
			off = append(off, g)
			continue
		}
		file := strings.ToLower(g.File)
		stay[file], pictured[file], pictured[strings.ToLower(g.Name)] = true, true, true
		for _, d := range g.Disks {
			needed[d.Path] = true
		}
	}
	b := make([]byte, 16)
	rand.Read(b)
	p := &removal{Key: hex.EncodeToString(b), stick: stick}
	take := func(path string) (stickFile, error) {
		i, err := os.Lstat(path)
		if err == nil && (!i.Mode().IsRegular() || !plainPath(stick, path)) {
			err = errors.New("it's a link to another place")
		}
		return stickFile{path, i}, err
	}
	lists := map[string]map[string][]os.DirEntry{}
	named := func(dir, name string) []os.DirEntry { // what has this name there, in small or large letters
		m := lists[dir]
		if m == nil {
			m = map[string][]os.DirEntry{}
			l, _ := os.ReadDir(dir)
			for _, e := range l {
				n := strings.ToLower(e.Name())
				m[n] = append(m[n], e)
			}
			lists[dir] = m
		}
		return m[strings.ToLower(name)]
	}
	ends := []string{".nfo"}
	for _, s := range append([]string{""}, shotEnds...) {
		for _, e := range pictureEnds {
			ends = append(ends, s+e)
		}
	}
	planned, kept := map[string]bool{}, map[string]bool{}
	same := map[string]*leaving{} // the same game twice on the stick is one game for the user
	for _, g := range off {
		k := g.Type + "|" + strings.ToLower(g.File) + "|" + diskKey(g.Disks[0])
		l := same[k]
		if l == nil {
			l = &leaving{Name: g.Name, File: g.File}
		}
		for _, d := range g.Disks {
			if needed[d.Path] {
				kept[d.Path] = true
				continue
			}
			f, err := take(d.Path)
			if err != nil {
				return nil, bad{"Nothing was removed. " + d.Path + " can't be removed: " + plainError(err)}
			}
			found := false
			for _, s := range source[diskKey(d)] {
				if i, err := os.Stat(s); err == nil {
					if os.SameFile(i, f.info) {
						return nil, bad{"Nothing was removed. " + d.Path + " is the same file as " + s + " in your game folders."}
					}
					found = true
				}
			}
			l.Only = l.Only || !found
			if !planned[d.Path] { // two chosen versions can share a disk
				planned[d.Path] = true
				l.files = append(l.files, f)
				p.Bytes += f.info.Size()
			}
		}
		if len(l.files) == 0 && len(g.Disks) > 0 && needed[g.Disks[0].Path] {
			continue
		}
		if same[k] == nil {
			same[k] = l
			p.Games = append(p.Games, l)
		}
		for _, dir := range []string{filepath.Join(stick, "Covers"), g.Dir} {
			if pictured[strings.ToLower(g.File)] {
				break
			}
			for _, end := range ends {
				for _, e := range named(dir, g.File+end) {
					if path := filepath.Join(dir, e.Name()); !planned[path] {
						planned[path] = true
						if f, err := take(path); err == nil {
							l.extras = append(l.extras, f)
						}
					}
				}
			}
		}
		if stay[strings.ToLower(g.File)] {
			continue
		}
		for _, dir := range []string{"AGM Data", "Launcher"} {
			for _, kind := range []string{"Saved games", "Saved disks"} {
				// only a folder that is really there with the game's name, so an odd name can never stand for all saved games
				for _, e := range named(filepath.Join(stick, dir, kind), g.File) {
					if path := filepath.Join(stick, dir, kind, e.Name()); e.IsDir() && !planned[path] && plainPath(stick, path) {
						planned[path] = true
						l.saves, l.Saves = append(l.saves, path), true
					}
				}
			}
		}
	}
	p.Kept = len(kept)
	if len(p.Games) == 0 {
		return nil, bad{"These games aren't on the stick any more. Choose Scan again."}
	}
	return p, nil
}

func removeFile(stick string, f stickFile) error {
	i, err := os.Lstat(f.path)
	if err != nil {
		return err
	}
	if !i.Mode().IsRegular() || i.Size() != f.info.Size() || !i.ModTime().Equal(f.info.ModTime()) || !plainPath(stick, f.path) {
		return errors.New("it changed since you were asked, so it was left alone")
	}
	return os.Remove(f.path)
}

func removeError(err error) string {
	if runtime.GOOS == "darwin" && errors.Is(err, syscall.EPERM) {
		return copyError(err)
	}
	return plainError(err)
}

// runRemoval stops only between games, so that no game is left with half its disks.
func runRemoval(p *removal, saves bool, tell func(func(*RemoveState)), stop func() bool) {
	row := 0
	for _, g := range p.Games {
		if stop() {
			tell(func(s *RemoveState) { s.Stopped = true })
			return
		}
		tell(func(s *RemoveState) { s.Current = g.Name })
		failed := false
		try := func(path string, err error) {
			if err != nil {
				failed = true
				tell(func(s *RemoveState) { s.Problems = append(s.Problems, filepath.Base(path)+": "+removeError(err)) })
			}
		}
		for _, f := range g.files {
			err := removeFile(p.stick, f)
			if err == nil {
				tell(func(s *RemoveState) { s.Bytes += f.info.Size() })
			}
			try(f.path, err)
		}
		if failed { // the game is still there, so what belongs to it stays too
			if row++; row == 5 {
				tell(func(s *RemoveState) {
					s.Error = "Stopped after five games in a row that could not be removed. Is the stick still connected, and not write-protected?"
				})
				return
			}
			continue
		}
		row = 0
		tell(func(s *RemoveState) { s.Done++ })
		for _, f := range g.extras {
			try(f.path, removeFile(p.stick, f))
		}
		if saves {
			for _, d := range g.saves {
				if i, err := os.Lstat(d); err == nil && i.IsDir() && plainPath(p.stick, d) {
					try(d, os.RemoveAll(d)) // doesn't follow links
				}
			}
		}
	}
}

// askRemoval says what removing these games would delete. The answer has a key, which startRemoval needs.
func (a *App) askRemoval(ids []string) (*removal, error) {
	a.mu.Lock()
	stick := a.set.Stick
	err := a.idle()
	if err == nil && a.progress.Running {
		err = bad{"Wait until the scan is done."}
	}
	wanted := map[string]bool{}
	for _, i := range ids {
		wanted[i] = true
	}
	var games []*Game
	for _, g := range a.games {
		if wanted[g.ID] && g.Stick == "yes" {
			games = append(games, g)
		}
	}
	a.plan = nil
	a.mu.Unlock()
	if err != nil {
		return nil, err
	}
	if stick == "" || !isDir(stick) {
		return nil, bad{"The stick isn't there. Put it in, or choose it again."}
	}
	p, err := planRemoval(games, stick, a.names(stick))
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.plan = p
	a.mu.Unlock()
	return p, nil
}

func (a *App) startRemoval(key string, saves bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.working() || a.progress.Running {
		return bad{"Wait until the scan or copy is done."}
	}
	p := a.plan
	if p == nil || key != p.Key || p.stick != a.set.Stick {
		return bad{"Nothing was removed, because the stick or the list changed. Choose Remove from stick again."}
	}
	if !isDir(p.stick) {
		return bad{"The stick isn't there. Put it in, or choose it again."}
	}
	a.plan = nil
	a.stopWork.Store(false)
	a.endQuiet()
	a.copy, a.covers = CopyState{}, CoverState{}
	a.remove = RemoveState{Running: true, Games: len(p.Games)}
	go func() {
		runRemoval(p, saves, func(f func(*RemoveState)) { a.mu.Lock(); f(&a.remove); a.mu.Unlock() }, a.stopWork.Load)
		a.afterWork(p.stick, func() { a.remove.Running, a.remove.Finished = false, true })
	}()
	return nil
}
