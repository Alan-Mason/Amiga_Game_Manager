// Amiga Game Manager Companion: choose games from folders on a PC or Mac and copy them to the USB stick of Amiga Game Manager.
// A small web server that only this computer can reach; the program's window shows a page from it.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui/index.html icon/icon.png
var ui embed.FS

var version = "dev"

type Drive struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Removable bool   `json:"removable"`
	Launcher  bool   `json:"launcher"`
}

type Settings struct {
	Sources   []string `json:"sources"`
	Stick     string   `json:"stick"`
	Selected  []string `json:"selected"`
	NoCovers  bool     `json:"noCovers,omitempty"`  // copy games without their covers
	NoUpdates bool     `json:"noUpdates,omitempty"` // don't look for new versions
}

type App struct {
	mu        sync.Mutex
	set       Settings
	games     []*Game
	list      int // goes up with every new list of games
	progress  Progress
	copy      CopyState
	covers    CoverState
	remove    RemoveState
	plan      *removal // what the page asked the user about
	stick     []*Game  // everything on the stick
	noCover   int
	index     *coverIndex    // the games database, if it was fetched
	counts    map[string]int // source folder -> games found
	browsing  atomic.Bool
	stopScan  *atomic.Bool
	stopWork  atomic.Bool
	pages     int
	lastPage  time.Time
	window    bool     // the page is in the program's own window, not in the browser
	stay      int      // goes up when the window can't close, because something is being written to the stick
	latest    *Release // the newest release, once it is known
	checked   bool     // the last look for it worked
	news      int      // goes up when there is something to tell about versions
	updating  bool     // the program on the stick is being replaced
	ejecting  bool     // the stick is being ejected
	seen      string   // the stick that the list was last looked up for, or "" when it wasn't there
	preparing bool     // a new stick is being prepared
	home      string   // settings folder
	key       string
	host      string
}

func (a *App) save() { // with the lock held
	b, _ := json.MarshalIndent(a.set, "", " ")
	f := filepath.Join(a.home, "settings.json")
	if os.WriteFile(f+".new", b, 0o600) == nil {
		os.Rename(f+".new", f)
	}
}

func inside(a, b string) bool { // is a in b, or b itself?
	if runtime.GOOS != "linux" {
		a, b = strings.ToLower(a), strings.ToLower(b)
	}
	r, err := filepath.Rel(b, a)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func isDir(p string) bool { i, err := os.Stat(p); return err == nil && i.IsDir() }
func hasLauncher(p string) bool {
	return (isDir(filepath.Join(p, "AGM Data")) || isDir(filepath.Join(p, "Launcher"))) && // the second one until 0.21
		slices.ContainsFunc([]string{"Amiga Game Manager.adf", "Game Launcher.adf"}, func(n string) bool { // the second one until 0.17
			_, err := os.Stat(filepath.Join(p, n))
			return err == nil
		})
}

func (a *App) scan() { a.scanFor(false) }

// scanFor reads the folders. quiet: the list of last time stays in use meanwhile.
func (a *App) scanFor(quiet bool) {
	a.mu.Lock()
	if a.stopScan != nil {
		a.stopScan.Store(true)
	}
	stop := &atomic.Bool{}
	a.stopScan = stop
	a.progress = Progress{Running: !quiet, Quiet: quiet}
	sources, stick := slices.Clone(a.set.Sources), a.set.Stick
	a.mu.Unlock()
	go func() {
		cacheFile := filepath.Join(a.home, "zips.json")
		cache := map[string]zipInfo{}
		if b, err := os.ReadFile(cacheFile); err == nil {
			if json.Unmarshal(b, &cache) != nil || cache == nil {
				cache = map[string]zipInfo{}
			}
		}
		tell := func(f func(*Progress)) {
			a.mu.Lock()
			if a.stopScan == stop {
				f(&a.progress)
			}
			a.mu.Unlock()
		}
		names := a.names(stick)
		games, counts := scanSources(sources, cache, names, tell, stop.Load)
		if stop.Load() {
			return
		}
		if b, err := json.Marshal(cache); err == nil {
			os.WriteFile(cacheFile, b, 0o600)
		}
		games, there, bare := withStick(games, stick, names)
		found := map[string]int{}
		for i, s := range sources {
			found[s] = counts[i]
		}
		a.mu.Lock()
		if a.stopScan != stop || stop.Load() {
			a.mu.Unlock()
			return
		}
		addDetails(games, a.index)
		a.games, a.stick, a.noCover, a.counts, a.progress.Running, a.progress.Quiet = games, there, bare, found, false, false
		a.list++
		a.mu.Unlock()
		a.saveList(sources, found, games)
	}()
}

// withStick looks at the stick afresh: marks what is on it, adds games that are only there, and counts those without a cover, details or screenshots.
func withStick(games []*Game, stick string, names map[string]string) (all, there []*Game, bare int) {
	for _, g := range games {
		if g.Source >= 0 {
			c := *g // the page may be reading the old list
			all = append(all, &c)
		}
	}
	if stick != "" && isDir(stick) {
		var on map[string]int64
		on, there = readStick(stick, names)
		markStick(all, on)
		all = append(all, onlyOnStick(all, there, names)...)
		bare = len(wantCovers(stick, there))
	} else {
		markStick(all, nil) // it was taken out
	}
	sortGames(all)
	return
}

// ---------- the page's questions ----------

type bad struct{ msg string }

func (b bad) Error() string { return b.msg }

func (a *App) state() map[string]any {
	a.mu.Lock()
	set, there, bare, counts, known, pages := a.set, len(a.stick), a.noCover, a.counts, a.index != nil, a.pages // a new scan makes a new map
	updates := a.updates()
	a.mu.Unlock()
	type src struct {
		Path string `json:"path"`
		OK   bool   `json:"ok"`
		// Games is -1 before the first scan. In: the folder is part of another one on the list, which has its games
		Games int  `json:"games"`
		In    bool `json:"in"`
	}
	srcs := []src{}
	for _, s := range set.Sources {
		n, ok := counts[s]
		if !ok {
			n = -1
		}
		in := slices.ContainsFunc(set.Sources, func(o string) bool { return o != s && inside(s, o) })
		srcs = append(srcs, src{s, isDir(s), n, in})
	}
	free, ok := int64(0), set.Stick != "" && isDir(set.Stick)
	if ok {
		free, _ = freeBytes(set.Stick)
	}
	on, has := 0, ""
	if ok {
		has = stickVersion(set.Stick)
		m, _ := readStick(set.Stick, nil)
		on = len(m)
	} else {
		there, bare = 0, 0
	}
	return map[string]any{"version": version, "os": runtime.GOOS, "sources": srcs, "stick": map[string]any{"path": set.Stick, "ok": ok, "free": free, "canEject": ok && stickDrive(set.Stick) != "", "canPrepare": ok && canPrepare(set.Stick), "empty": ok && emptyStick(set.Stick), "ownWorkbench": ok && ownWorkbench(set.Stick), "package": ok && hasPackage(set.Stick), "files": on, "games": there, "noCover": bare,
		"launcher": ok && hasLauncher(set.Stick), "version": has, "old": has != "" && updates["stick"] != "" && newer(updates["stick"].(string), has)}, "updates": updates, "selected": set.Selected, "details": known, "getCovers": !set.NoCovers, "maxGames": maxGames, "pages": pages}
}

// working: something is being written to the stick. The caller holds the lock.
func (a *App) working() bool {
	return a.copy.Running || a.covers.Running || a.remove.Running || a.updating || a.ejecting || a.preparing
}

func (a *App) idle() error {
	if a.working() {
		return bad{"Wait until the work on the stick is done, or stop it first."}
	}
	return nil
}

func (a *App) api(name string, r *http.Request) (any, error) {
	var in struct {
		Path   string   `json:"path"`
		IDs    []string `json:"ids"`
		Covers bool     `json:"covers"`
		Key    string   `json:"key"`
		Saves  bool     `json:"saves"`
	}
	if r.Method == "POST" {
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			return nil, bad{"The request could not be read."}
		}
	}
	path := strings.Trim(strings.TrimSpace(in.Path), `"`)
	if path != "" {
		path = filepath.Clean(path)
	}
	switch name {
	case "GET state":
		return a.state(), nil
	case "GET games":
		a.mu.Lock()
		defer a.mu.Unlock()
		b, err := json.Marshal(a.games)
		return json.RawMessage(b), err
	case "GET drives":
		l := listDrives()
		for i := range l {
			if l[i].Removable {
				l[i].Launcher = hasLauncher(l[i].Path)
			}
		}
		if l == nil {
			l = []Drive{}
		}
		return l, nil
	case "POST folders":
		return folders(path)
	case "POST browse":
		title, button := "Choose folders with games", "Add"
		if runtime.GOOS == "windows" {
			title += " (Windows shows no files here)"
		}
		if in.Path != "add" {
			title, button = "Choose the USB stick", "Use this stick"
		}
		if !a.browsing.CompareAndSwap(false, true) {
			return nil, bad{"The folder window is already open. It may be behind this one."}
		}
		defer a.browsing.Store(false)
		l, err := browse(title, button, in.Path == "add")
		if err != nil {
			return map[string]any{"own": true}, nil // the page has a simple chooser of its own
		}
		return map[string]any{"paths": l}, nil
	case "POST covers":
		return true, a.startCovers()
	case "POST details":
		return true, a.startDetails()
	case "POST info":
		return a.info(in.Path), nil
	case "POST add", "POST stick":
		if !filepath.IsAbs(path) || !isDir(path) {
			return nil, bad{"That folder can't be opened. Check the path."}
		}
		a.mu.Lock()
		defer func() { a.mu.Unlock(); a.scan() }()
		if err := a.idle(); err != nil {
			return nil, err
		}
		const clash = "The game folders and the stick have to be separate places."
		if name == "POST stick" {
			for _, s := range a.set.Sources {
				if inside(s, path) || inside(path, s) {
					return nil, bad{clash}
				}
			}
			a.set.Stick = path
		} else {
			if a.set.Stick != "" && (inside(path, a.set.Stick) || inside(a.set.Stick, path)) {
				return nil, bad{clash}
			}
			if !slices.Contains(a.set.Sources, path) {
				a.set.Sources = append(a.set.Sources, path)
			}
		}
		a.save()
		return true, nil
	case "POST remove":
		a.mu.Lock()
		defer func() { a.mu.Unlock(); a.scan() }()
		if err := a.idle(); err != nil {
			return nil, err
		}
		a.set.Sources = slices.DeleteFunc(a.set.Sources, func(s string) bool { return s == path })
		a.save()
		return true, nil
	case "POST scan":
		a.mu.Lock()
		err := a.idle()
		a.mu.Unlock()
		if err == nil {
			a.scan()
		}
		return true, err
	case "POST select":
		a.mu.Lock()
		defer a.mu.Unlock()
		a.set.Selected = in.IDs
		a.save()
		return true, nil
	case "POST copy":
		return true, a.startCopy(in.IDs, in.Covers)
	case "POST unstick": // what would go; nothing is removed yet
		return a.askRemoval(in.IDs)
	case "POST unstickNow":
		return true, a.startRemoval(in.Key, in.Saves)
	case "POST updates": // on or off
		a.mu.Lock()
		a.set.NoUpdates = in.Path != "on"
		a.latest, a.checked = nil, false
		a.save()
		a.mu.Unlock()
		a.checkUpdates()
		return true, nil
	case "POST release":
		return true, a.openRelease(in.Path)
	case "POST update":
		return a.updateStick()
	case "POST prepare":
		return a.prepareStick()
	case "POST eject":
		return true, a.ejectStick()
	case "POST stop":
		a.stopWork.Store(true)
		return true, nil
	case "POST quit":
		a.mu.Lock()
		err := a.idle()
		a.mu.Unlock()
		if err == nil {
			time.AfterFunc(300*time.Millisecond, func() { os.Exit(0) })
		}
		return true, err
	}
	return nil, bad{"Unknown request."}
}

func (a *App) startCopy(ids []string, covers bool) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.working() || a.progress.Running {
		return bad{"Wait until the scan or copy is done."}
	}
	stick := a.set.Stick
	if stick == "" || !isDir(stick) {
		return bad{"The stick isn't there. Put it in, or choose it again."}
	}
	wanted := map[string]bool{}
	for _, i := range ids {
		wanted[i] = true
	}
	var games []*Game
	for _, g := range a.games {
		if wanted[g.ID] && g.Source >= 0 {
			games = append(games, g)
		}
	}
	on, _ := readStick(stick, nil)
	jobs, skipped, problems := planCopy(games, stick, on)
	var bytes, need int64
	for _, j := range jobs {
		bytes += j.size
		need += (j.size + 65535) / 65536 * 65536 // files take whole blocks
	}
	if free, ok := freeBytes(stick); ok && need > free {
		return bad{fmt.Sprintf("Not enough room: these games need %.1f GB and the stick has %.1f GB free.", float64(need)/1e9, float64(free)/1e9)}
	}
	a.stopWork.Store(false)
	a.endQuiet()
	a.covers, a.remove = CoverState{}, RemoveState{}
	a.copy = CopyState{Running: true, Files: len(jobs), Skipped: skipped, BytesAll: bytes, Problems: problems}
	if a.set.NoCovers == covers {
		a.set.NoCovers = !covers
		a.save()
	}
	go func() {
		runCopy(jobs, func(f func(*CopyState)) { a.mu.Lock(); f(&a.copy); a.mu.Unlock() }, a.stopWork.Load)
		var todo []want
		a.afterWork(stick, func() {
			a.copy.Running, a.copy.Finished = false, true
			if covers && !a.copy.Stopped && a.copy.Error == "" {
				if todo = wantCovers(stick, copiedGames(a.stick, games)); len(todo) > 0 {
					a.covers = CoverState{Kind: "covers", After: true, Running: true}
				}
			}
		})
		if len(todo) > 0 {
			a.getCovers(stick, todo)
		}
	}()
	return nil
}

// copiedGames: those games on the stick that have a file of the chosen ones
func copiedGames(stick, chosen []*Game) (l []*Game) {
	names := map[string]bool{}
	for _, g := range chosen {
		for _, d := range g.Disks {
			names[strings.ToLower(filepath.Base(d.Path))] = true
		}
	}
	for _, g := range stick {
		if slices.ContainsFunc(g.Disks, func(d Disk) bool { return names[strings.ToLower(filepath.Base(d.Path))] }) {
			l = append(l, g)
		}
	}
	return
}

func (a *App) afterWork(stick string, done func()) {
	a.mu.Lock()
	games := a.games
	a.mu.Unlock()
	games, there, bare := withStick(games, stick, a.names(stick))
	a.mu.Lock()
	addDetails(games, a.index)
	a.games, a.stick, a.noCover = games, there, bare
	done()
	a.list++
	a.mu.Unlock()
}

// endQuiet stops looking for changes, which would come with an outdated view of the stick.
func (a *App) endQuiet() {
	if a.progress.Quiet {
		a.stopScan.Store(true)
		a.progress.Quiet = false
	}
}

func (a *App) startCovers() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.working() || a.progress.Running {
		return bad{"Wait until the scan or copy is done."}
	}
	stick := a.set.Stick
	if stick == "" || !isDir(stick) {
		return bad{"The stick isn't there. Put it in, or choose it again."}
	}
	todo := wantCovers(stick, a.stick)
	if len(todo) == 0 {
		return bad{"Every game on the stick already has a cover, details and screenshots."}
	}
	a.stopWork.Store(false)
	a.endQuiet()
	a.covers, a.remove = CoverState{Kind: "covers", Running: true}, RemoveState{}
	go a.getCovers(stick, todo)
	return nil
}

func (a *App) getCovers(stick string, todo []want) {
	runCovers(stick, a.home, todo, a.names(stick), func(x *coverIndex) { a.mu.Lock(); a.index = x; a.mu.Unlock() }, func(f func(*CoverState)) { a.mu.Lock(); f(&a.covers); a.mu.Unlock() }, a.stopWork.Load)
	a.afterWork(stick, func() { a.covers.Running, a.covers.Finished = false, true })
}

// folders: what is in a folder, for the page's folder chooser. Without a path: the places to start from.
func folders(path string) (any, error) {
	type entry struct {
		Name string `json:"name"`
		Path string `json:"path"`
	}
	out := struct {
		Path    string  `json:"path"`
		Parent  string  `json:"parent"`
		Top     bool    `json:"top"`
		Folders []entry `json:"folders"`
		Files   int     `json:"files"`
	}{Path: path, Folders: []entry{}}
	if path == "" {
		out.Top = true
		if h, err := os.UserHomeDir(); err == nil {
			out.Folders = append(out.Folders, entry{"Home", h})
			for _, n := range []string{"Desktop", "Documents", "Downloads"} {
				if p := filepath.Join(h, n); isDir(p) {
					out.Folders = append(out.Folders, entry{n, p})
				}
			}
		}
		for _, d := range listDrives() {
			out.Folders = append(out.Folders, entry{strings.TrimSpace(d.Name + "  " + d.Path), d.Path})
		}
		return out, nil
	}
	if !filepath.IsAbs(path) {
		return nil, bad{"Type the whole path."}
	}
	list, err := os.ReadDir(path)
	if err != nil {
		return nil, bad{"That folder can't be opened: " + plainError(err)}
	}
	if p := filepath.Dir(path); p != path {
		out.Parent = p
	}
	for _, e := range list {
		n := e.Name()
		if strings.HasPrefix(n, ".") || strings.HasPrefix(n, "$") {
			continue
		}
		p := filepath.Join(path, n)
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 && isDir(p) {
			out.Folders = append(out.Folders, entry{n, p})
		} else if ending(n, ".lha") || ending(n, ".adf") || ending(n, ".zip") {
			out.Files++
		}
	}
	sort.Slice(out.Folders, func(i, j int) bool {
		return strings.ToLower(out.Folders[i].Name) < strings.ToLower(out.Folders[j].Name)
	})
	return out, nil
}

// events keeps the page up to date, and tells the program that the page is still open.
func (a *App) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	flush, _ := w.(http.Flusher)
	a.mu.Lock()
	a.pages++
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.pages--; a.lastPage = time.Now(); a.mu.Unlock() }()
	last, quiet := "", 0
	for {
		a.mu.Lock()
		b, _ := json.Marshal(map[string]any{"scan": a.progress, "copy": a.copy, "covers": a.covers, "remove": a.remove, "list": a.list, "stay": a.stay, "news": a.news, "updating": a.updating, "ejecting": a.ejecting, "preparing": a.preparing})
		a.mu.Unlock()
		quiet++
		if string(b) != last || quiet > 30 {
			last, quiet = string(b), 0
			if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
				return
			}
			flush.Flush()
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'none'")
	key := r.Header.Get("X-Key")
	if key == "" && (r.URL.Path == "/" || r.URL.Path == "/events" || r.URL.Path == "/picture" || r.URL.Path == "/icon") {
		key = r.URL.Query().Get("k")
	}
	if r.Host != a.host || key != a.key { // other web pages must not be able to use this program
		http.Error(w, "Start Amiga Game Manager Companion again to open its page.", http.StatusForbidden)
		return
	}
	switch {
	case r.URL.Path == "/":
		b, _ := ui.ReadFile("ui/index.html")
		h.Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	case r.URL.Path == "/events":
		a.events(w, r)
	case r.URL.Path == "/icon":
		b, _ := ui.ReadFile("icon/icon.png")
		h.Set("Content-Type", "image/png")
		w.Write(b)
	case r.URL.Path == "/picture":
		a.servePicture(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/"):
		out, err := a.api(r.Method+" "+r.URL.Path[5:], r)
		h.Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			out = map[string]string{"error": err.Error()}
		}
		json.NewEncoder(w).Encode(out)
	default:
		http.NotFound(w, r)
	}
}

func newApp(home string) *App {
	b := make([]byte, 16)
	rand.Read(b)
	a := &App{home: home, key: hex.EncodeToString(b), lastPage: time.Now().Add(2 * time.Minute)}
	os.MkdirAll(home, 0o700)
	if b, err := os.ReadFile(filepath.Join(home, "settings.json")); err == nil {
		json.Unmarshal(b, &a.set)
	}
	return a
}

// settingsFolder: the program had other names before, so its settings move to the new one.
func settingsFolder(in string) string {
	home := filepath.Join(in, "Amiga Game Manager Companion")
	for _, n := range []string{"Game Launcher Stick Manager", "A1200 Game Picker"} { // 0.6 to 0.8, and before
		if old := filepath.Join(in, n); !isDir(home) && isDir(old) && os.Rename(old, home) != nil {
			return old // still in use: next time
		}
	}
	return home
}

func main() {
	home := os.Getenv("STICKMANAGER_HOME")
	if home == "" {
		c, err := os.UserConfigDir()
		if err != nil {
			c = os.TempDir()
		}
		home = settingsFolder(c)
	}
	os.Chdir(os.TempDir()) // the shortcut starts in the installed folder, which the uninstaller could not remove then
	a := newApp(home)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		sayError("Amiga Game Manager Companion could not start: " + err.Error())
		os.Exit(1)
	}
	a.host = l.Addr().String()
	if a.set.Stick == "" {
		for _, d := range listDrives() {
			if d.Removable && hasLauncher(d.Path) {
				a.set.Stick = d.Path
				break
			}
		}
	}
	a.progress.Running = true
	go a.checkUpdates()
	go func() {
		a.mu.Lock()
		a.index = savedIndex(home)
		a.mu.Unlock()
		a.scanFor(a.restore())
	}()
	go a.watchStick()
	go func() { // the program ends a minute after its page in the browser is closed
		for range time.Tick(5 * time.Second) {
			a.mu.Lock()
			if !a.window && a.pages == 0 && !a.working() && time.Since(a.lastPage) > time.Minute {
				os.Exit(0)
			}
			a.mu.Unlock()
		}
	}()
	url := "http://" + a.host + "/?k=" + a.key
	if os.Getenv("STICKMANAGER_NOPAGE") != "" {
		fmt.Println(url)
		http.Serve(l, a)
		return
	}
	if os.Getenv("STICKMANAGER_SHOWURL") != "" { // for test/window.py
		fmt.Println(url)
	}
	go http.Serve(l, a)
	browser := func() { a.inBrowser(url) }
	if os.Getenv("STICKMANAGER_BROWSER") == "" {
		a.mu.Lock()
		a.window = true
		a.mu.Unlock()
		if showWindow(url, home, a.mayClose, browser) {
			os.Exit(0)
		}
	}
	browser()
}

func init() { runtime.LockOSThread() } // windows belong to the first thread: a Mac insists on it

// inBrowser is for a computer that can't show the page in a window of our own. It never returns.
func (a *App) inBrowser(url string) {
	a.mu.Lock()
	a.window, a.lastPage = false, time.Now()
	a.mu.Unlock()
	openPage(url)
	select {}
}

// mayClose says if the window can close now. While something is being written to the stick it can't, and the page says why.
func (a *App) mayClose() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.working() {
		a.stay++
		return false
	}
	return true
}
