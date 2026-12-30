package main

import (
	"archive/zip"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

// Limits of the launcher on the THEA1200
const (
	maxDisks = 20
	maxZip   = 64 << 20
	maxGames = 8000
)

type Disk struct {
	Num  int    `json:"num"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type Game struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"` // whd or adf
	File    string   `json:"file"` // file name without its ending and disk number
	Name    string   `json:"name"`
	Key     string   `json:"key"` // the same for all versions of one game
	Dir     string   `json:"dir"`
	Source  int      `json:"source"` // -1: only on the stick
	Disks   []Disk   `json:"disks"`
	Count   int      `json:"count"` // floppies; more than len(Disks) if they share one .zip
	Missing []int    `json:"missing,omitempty"`
	Also    []string `json:"also,omitempty"`      // folders with an exact copy
	Stick   string   `json:"stick,omitempty"`     // yes, part, or other: a different file of that name is there
	Empty   bool     `json:"installer,omitempty"` // a WHDLoad file with only the installer: the game isn't in it
	Tags

	Sub    string   `json:"sub,omitempty"`    // folder below ADF: "AGA" if only the source folder says so, because the launcher needs to see it
	Genres []string `json:"genres,omitempty"` // from the games database
	Known  bool     `json:"known,omitempty"`  // the games database has it

	stem  string
	total int
}

func (g *Game) setID() {
	h := sha1.Sum([]byte(g.Type + "|" + g.Disks[0].Path + "|" + g.File))
	g.ID = hex.EncodeToString(h[:8])
}

type found struct {
	path, name string
	size       int64
	mod        int64
	floppies   int // in a .zip
	bad        bool
	empty      bool // an .lha with only an installer
}

type zipInfo struct {
	Size, Mod int64
	Floppies  int
	Empty     bool `json:",omitempty"`
}

type Progress struct {
	Running bool     `json:"running"`
	Quiet   bool     `json:"quiet"` // looking for changes while the remembered list is shown
	Files   int64    `json:"files"`
	Zips    int64    `json:"zips"`
	ZipsAll int64    `json:"zipsAll"`
	Folder  string   `json:"folder"`
	Errors  []string `json:"errors,omitempty"`
	Ignored int      `json:"ignored"` // archives and disk images the launcher can't use
}

func ending(f, e string) bool { return len(f) > len(e) && strings.EqualFold(f[len(f)-len(e):], e) }

// countFloppies looks in the .zip's list of files only, so it is quick.
func countFloppies(path string) (int, error) {
	z, err := zip.OpenReader(path)
	if err != nil {
		return 0, err
	}
	defer z.Close()
	n := 0
	for _, f := range z.File {
		if ending(f.Name, ".adf") && f.Flags&1 == 0 && f.UncompressedSize64 > 0 && f.UncompressedSize64 <= 4<<20 {
			n++
		}
	}
	return min(n, maxDisks), nil
}

// scanSources reads the folders and never writes to them.
func scanSources(sources []string, cache map[string]zipInfo, names map[string]string, tell func(func(*Progress)), stop func() bool) ([]*Game, []int) {
	type folder struct {
		source int
		dir    string
		files  []*found
	}
	var folders []*folder
	var zips []*found
	var files int64
	fail := func(p string, err error) {
		tell(func(s *Progress) {
			if len(s.Errors) < 50 {
				s.Errors = append(s.Errors, fmt.Sprintf("%s: %v", p, plainError(err)))
			}
		})
	}
	seenDir := map[string]bool{} // a folder inside another chosen folder counts once
	for i, src := range sources {
		at := map[string]*folder{}
		filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
			if stop() {
				return filepath.SkipAll
			}
			if err != nil {
				fail(p, err)
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			n := d.Name()
			if p != src && (strings.HasPrefix(n, ".") || n == "$RECYCLE.BIN" || n == "System Volume Information") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() {
				if seenDir[p] {
					return filepath.SkipDir
				}
				seenDir[p] = true
				tell(func(s *Progress) { s.Folder = p })
				return nil
			}
			if files++; files%64 == 0 {
				tell(func(s *Progress) { s.Files = files })
			}
			lha, adf, z := ending(n, ".lha"), ending(n, ".adf"), ending(n, ".zip")
			if !lha && !adf && !z {
				for _, e := range []string{".lzx", ".adz", ".dms", ".ipf", ".7z", ".rar"} {
					if ending(n, e) {
						tell(func(s *Progress) { s.Ignored++ })
					}
				}
				return nil
			}
			info, err := d.Info()
			if err != nil {
				fail(p, err)
				return nil
			}
			if !info.Mode().IsRegular() {
				return nil
			}
			f := &found{path: p, name: n, size: info.Size(), mod: info.ModTime().UnixNano()}
			if z || lha && names[strings.ToLower(n[:len(n)-4])] == "" { // everything in the package's list has its game
				zips = append(zips, f)
			}
			dir := filepath.Dir(p)
			if at[dir] == nil {
				at[dir] = &folder{source: i, dir: dir}
				folders = append(folders, at[dir])
			}
			at[dir].files = append(at[dir].files, f)
			return nil
		})
	}
	tell(func(s *Progress) { s.Files, s.ZipsAll = files, int64(len(zips)) })

	var next, done atomic.Int64
	var wg sync.WaitGroup
	var lock sync.Mutex
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := next.Add(1) - 1
				if i >= int64(len(zips)) || stop() {
					return
				}
				f := zips[i]
				lock.Lock()
				c, ok := cache[f.path]
				lock.Unlock()
				if ok && c.Size == f.size && c.Mod == f.mod {
					f.floppies, f.empty = c.Floppies, c.Empty
				} else if ending(f.name, ".lha") {
					f.empty = onlyInstaller(f.path)
					lock.Lock()
					cache[f.path] = zipInfo{f.size, f.mod, 0, f.empty}
					lock.Unlock()
				} else if f.size > maxZip {
					f.floppies = 0
				} else if n, err := countFloppies(f.path); err != nil {
					f.bad = true
					fail(f.path, err)
				} else {
					f.floppies = n
					lock.Lock()
					cache[f.path] = zipInfo{f.size, f.mod, n, false}
					lock.Unlock()
				}
				if f.floppies == 0 && !f.bad && !ending(f.name, ".lha") {
					tell(func(s *Progress) { s.Ignored++ })
				}
				if n := done.Add(1); n%16 == 0 || n == int64(len(zips)) {
					tell(func(s *Progress) { s.Zips = n })
				}
			}
		}()
	}
	wg.Wait()
	if stop() {
		return nil, nil
	}

	counts := make([]int, len(sources)) // games in each source, exact copies too
	var all []*Game
	same := map[string]*Game{}
	for _, fo := range folders {
		rel, _ := filepath.Rel(filepath.Dir(sources[fo.source]), fo.dir)
		for _, g := range groupFolder(fo.files, rel, names) {
			g.Dir, g.Source = fo.dir, fo.source
			counts[fo.source]++
			k := g.Type
			for _, d := range g.Disks {
				k += "|" + diskKey(d)
			}
			if o := same[k]; o != nil {
				o.Also = append(o.Also, fo.dir)
				continue
			}
			same[k] = g
			g.setID()
			all = append(all, g)
		}
	}
	return all, counts
}

// groupFolder makes games of the files in one folder, as the launcher does (add_disk and complete_sets in launcher.c).
func groupFolder(files []*found, rel string, names map[string]string) []*Game {
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].name) < strings.ToLower(files[j].name) })
	var games []*Game
	open := map[string][]*Game{}
	for _, f := range files {
		stem := f.name[:len(f.name)-4]
		if ending(f.name, ".lha") {
			g := &Game{Type: "whd", File: stem, Name: names[strings.ToLower(stem)], Tags: whdTags(stem), Disks: []Disk{{0, f.path, f.size}}, Empty: f.empty}
			if g.Name == "" {
				g.Name = pretty(stem)
			}
			g.Key = titleKey(g.Name)
			games = append(games, g)
			continue
		}
		if ending(f.name, ".zip") && f.floppies == 0 {
			continue
		}
		base, pre, num, total := diskPart(stem)
		d, floppies := Disk{num, f.path, f.size}, max(f.floppies, 1)
		var g *Game
		if num > 0 {
			for _, o := range open[strings.ToLower(base)] {
				if len(o.Disks) < maxDisks && !hasDisk(o, num) {
					g = o
					break
				}
			}
		}
		if g == nil {
			g = &Game{Type: "adf", File: base, Name: adfName(base), stem: strings.ToLower(pre), total: total}
			var folder bool
			if g.Tags, folder = adfTags(base, rel); folder {
				g.Sub = "AGA"
			}
			g.Key = titleKey(g.Name)
			games = append(games, g)
			if num > 0 {
				open[strings.ToLower(base)] = append(open[strings.ToLower(base)], g)
			}
		}
		g.add(d)
		if len(g.Disks) == 1 {
			g.Count = floppies
		} else {
			g.Count = len(g.Disks)
		}
	}
	return completeSets(games)
}

func hasDisk(g *Game, n int) bool {
	return slices.ContainsFunc(g.Disks, func(d Disk) bool { return d.Num == n })
}
func (g *Game) add(d Disk) {
	g.Disks = append(g.Disks, d)
	sort.SliceStable(g.Disks, func(i, j int) bool { return g.Disks[i].Num < g.Disks[j].Num })
}

// Collections often keep only the disks that differ: "(Disk 1 of 2)[t]" goes with a plain "(Disk 2 of 2)". So a missing disk comes from
// a set that is alike up to the disk number, and a set without a first disk of its own is only shown if no other set has one.
func completeSets(games []*Game) []*Game {
	sets := map[string][]*Game{}
	for _, g := range games {
		if g.stem != "" {
			sets[g.stem] = append(sets[g.stem], g)
		}
	}
	drop := map[*Game]bool{}
	for _, set := range sets {
		sort.SliceStable(set, func(i, j int) bool { return len(set[i].File) < len(set[j].File) })
		own := make([][]Disk, len(set))
		first := false
		for i, g := range set {
			own[i] = slices.Clone(g.Disks)
			first = first || hasDisk(g, 1)
		}
		for _, g := range set {
			if first && !hasDisk(g, 1) {
				drop[g] = true
				continue
			}
			for n := 1; n <= g.total && n <= maxDisks; n++ {
				if hasDisk(g, n) {
					continue
				}
				for try := 0; try < 2 && hasDisk(g, 1); try++ { // first from sets with as many disks
					for k, disks := range own {
						if i := slices.IndexFunc(disks, func(d Disk) bool { return d.Num == n }); i >= 0 && !hasDisk(g, n) && (try == 1 || set[k].total == g.total) {
							g.add(disks[i])
						}
					}
				}
				if !hasDisk(g, n) && !(len(g.Disks) == 1 && g.Count > 1) {
					g.Missing = append(g.Missing, n)
				}
			}
			g.Count = max(g.Count, len(g.Disks))
		}
	}
	return slices.DeleteFunc(games, func(g *Game) bool { return drop[g] })
}

// ---------- the stick ----------

var stickDirs = []string{"WHDLoad", "ADF", "Games", "Demos", "Programs"} // where the launcher looks

// readStick finds the games on the stick, as deep as the launcher looks, and gives file name in small letters -> size.
func readStick(root string, names map[string]string) (map[string]int64, []*Game) {
	m := map[string]int64{}
	var games []*Game
	var look func(dir, rel string, depth int, zips bool)
	look = func(dir, rel string, depth int, zips bool) { // zips: a .zip here holds a floppy
		var files []*found
		list, _ := os.ReadDir(dir)
		for _, e := range list {
			n := e.Name()
			if strings.HasPrefix(n, ".") {
				continue
			}
			if e.IsDir() {
				if depth > 0 {
					look(filepath.Join(dir, n), filepath.Join(rel, n), depth-1, zips || strings.EqualFold(n, "ADF"))
				}
			} else if ending(n, ".lha") || ending(n, ".adf") || ending(n, ".zip") {
				if i, err := e.Info(); err == nil {
					m[strings.ToLower(n)] = i.Size()
					if zips || !ending(n, ".zip") {
						files = append(files, &found{path: filepath.Join(dir, n), name: n, size: i.Size(), floppies: 1})
					}
				}
			}
		}
		for _, g := range groupFolder(files, rel, names) {
			g.Dir, g.Source, g.Stick = dir, -1, "yes"
			g.setID()
			games = append(games, g)
		}
	}
	for _, d := range stickDirs {
		look(filepath.Join(root, d), d, 3, d == "ADF")
	}
	return m, games
}

func diskKey(d Disk) string {
	return fmt.Sprintf("%s:%d", strings.ToLower(filepath.Base(d.Path)), d.Size)
}

// onlyOnStick: the games on the stick that are in none of the source folders
func onlyOnStick(games, stick []*Game, names map[string]string) (l []*Game) {
	have := map[string]bool{}
	for _, g := range games {
		for _, d := range g.Disks {
			have[diskKey(d)] = true
		}
	}
	for _, g := range stick {
		if have[diskKey(g.Disks[0])] {
			continue
		}
		if g.Type == "whd" && names[strings.ToLower(g.File)] == "" {
			g.Empty = onlyInstaller(g.Disks[0].Path)
		}
		if d := g.Disks[0].Path; len(g.Disks) == 1 && ending(d, ".zip") {
			if n, err := countFloppies(d); err == nil && n > 1 {
				g.Count = n
			}
		}
		l = append(l, g)
	}
	return
}

func sortGames(l []*Game) {
	sort.SliceStable(l, func(i, j int) bool { return strings.ToLower(l[i].Name) < strings.ToLower(l[j].Name) })
}

func markStick(games []*Game, on map[string]int64) {
	for _, g := range games {
		there, other := 0, false
		for _, d := range g.Disks {
			if size, ok := on[strings.ToLower(filepath.Base(d.Path))]; ok && size == d.Size {
				there++
			} else if ok {
				other = true
			}
		}
		switch {
		case other:
			g.Stick = "other"
		case there == len(g.Disks):
			g.Stick = "yes"
		case there > 0:
			g.Stick = "part"
		default:
			g.Stick = ""
		}
	}
}

var listEntry = regexp.MustCompile(`<game filename="([^"]+)"[^>]*>\s*<name>([^<]*)<`)

// The WHDLoad package on the stick has a list with the proper names of games.
func listedNames(stick string) map[string]string {
	m := map[string]string{}
	if stick == "" {
		return m
	}
	b, err := os.ReadFile(filepath.Join(stick, "THEA1200", "whdboot", "game-data", "whdload_db.xml"))
	if err != nil {
		return m
	}
	for _, e := range listEntry.FindAllSubmatch(b, -1) {
		m[strings.ToLower(html.UnescapeString(string(e[1])))] = strings.TrimSpace(html.UnescapeString(string(e[2])))
	}
	return m
}
