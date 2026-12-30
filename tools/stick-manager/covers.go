package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Covers, dates and descriptions from the LaunchBox Games Database, matched as "Get covers and details" did, which was on the stick until 0.21.

var (
	coverData     = "https://gamesdb.launchbox-app.com/Metadata.zip"
	coverPictures = "https://images.launchbox-app.com/"
)

const coverW, coverH = 500, 650
const shotW, shotH = 640, 512

var (
	pictureEnds = []string{".jpg", ".png", ".jpeg"}
	shotEnds    = []string{".screenshot1", ".screenshot2"} // after the name of the game's file, and before the ending of a picture
)

type CoverState struct {
	Kind     string   `json:"kind"`  // covers, or details: only the database
	After    bool     `json:"after"` // it follows a copy, for the copied games
	Running  bool     `json:"running"`
	Finished bool     `json:"finished"`
	Stopped  bool     `json:"stopped"`
	Error    string   `json:"error,omitempty"`
	Step     string   `json:"step"`
	Done     int64    `json:"done"`
	All      int64    `json:"all"`
	Pictures int      `json:"pictures"`
	Shots    int      `json:"shots"` // games that got screenshots
	Notes    int      `json:"notes"`
	Missing  []string `json:"missing,omitempty"`
}

type entry struct {
	name, platform, overview, year, date, maker, genre string
	votes                                              int
	other                                              []string
	pics                                               [][3]string // kind, region, file
}

// ---------- names ----------

var plainLetters = func() *strings.Replacer {
	var p []string
	for _, s := range []string{"aàáâãäåāă", "cçćč", "dď", "eèéêëēęě", "gğ", "iìíîïī", "lĺľ", "nñńň", "oòóôõöōő", "rŕř", "sśşš", "tťţ", "uùúûüūůű", "yýÿ", "zźżž"} {
		r := []rune(s)
		for _, c := range r[1:] {
			p = append(p, string(c), string(r[0]))
		}
	}
	return strings.NewReplacer(append(p, "'", "", "\u2019", "")...)
}()

var (
	inBrackets  = regexp.MustCompile(`\(.*?\)|\[.*?\]`)
	coverSmall  = map[string]bool{"the": true, "a": true, "an": true, "and": true, "le": true, "la": true, "les": true}
	coverEnds   = " aga ntsc pal cd cd32 cdtv ecs ocs files image alt demo preview enhanced fr de it es pl "
	fileVersion = regexp.MustCompile(`[_ ][vV][0-9]`)
	mediaEnd    = regexp.MustCompile(`(?i)(\s+MT\s*32|\s+[0-9]+\s*Disk)$`)
	titleStart  = regexp.MustCompile(`: | - |/`)
	owners      = regexp.MustCompile(`^(Sid Meier's|Disney's) `)
	pictureName = regexp.MustCompile(`(?i)^[\w.\-]+\.(jpg|jpeg|png)$`)
	spaces      = regexp.MustCompile(`\s+`)
)

func coverKey(s string) string {
	s = plainLetters.Replace(strings.ToLower(inBrackets.ReplaceAllString(s, " ")))
	k := ""
	for _, w := range keyWord.FindAllString(s, -1) {
		if coverSmall[w] {
			continue
		}
		if r := keyRoman[w]; r != "" {
			w = r
		}
		k += w
	}
	return k
}

func splitWords(s string) string { // AlienBreed2 -> Alien Breed 2
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i > 0 && (isUpper(s[i]) && (isLower(s[i-1]) || isDigit(s[i-1])) || isDigit(s[i]) && isAlpha(s[i-1])) {
			b.WriteByte(' ')
		}
		b.WriteByte(s[i])
	}
	return strings.ReplaceAll(b.String(), "_", " ")
}

// coverKeys: the ways a game may be called, best first
func coverKeys(file, listed string) (keys []string) {
	var first, last []string
	for _, n := range []string{listed, splitWords(fileVersion.Split(file, 2)[0])} {
		if n == "" {
			continue
		}
		first = append(first, n)
		s := strings.TrimSpace(inBrackets.ReplaceAllString(n, " "))
		t := mediaEnd.ReplaceAllString(s, "")
		for {
			i := strings.LastIndexByte(t, ' ')
			if i < 1 || !strings.Contains(coverEnds, " "+strings.ToLower(t[i+1:])+" ") {
				break
			}
			t = strings.TrimRight(t[:i], " ")
		}
		if t != s {
			first = append(first, t)
		}
		if i := strings.IndexByte(t, '&'); i > 3 { // "Falcon & Mission Disks"
			last = append(last, t[:i])
		}
	}
	for _, n := range append(first, last...) {
		if k := coverKey(n); k != "" && !slices.Contains(keys, k) {
			keys = append(keys, k)
		}
	}
	return
}

type coverIndex struct {
	full, start, end map[string][]*entry // by whole title, its first part, or what follows the colon
	sorted           []string            // the keys of full
	lock             sync.Mutex
	found            map[string]*entry // earlier answers, by file and name
}

func newCoverIndex(all []*entry) *coverIndex {
	x := &coverIndex{full: map[string][]*entry{}, start: map[string][]*entry{}, end: map[string][]*entry{}, found: map[string]*entry{}}
	add := func(m map[string][]*entry, k string, e *entry) {
		if k != "" && !slices.Contains(m[k], e) {
			m[k] = append(m[k], e)
		}
	}
	for _, e := range all {
		for _, n := range append([]string{e.name}, e.other...) {
			add(x.full, coverKey(n), e)
			if s := titleStart.Split(n, 2)[0]; s != n && len(coverKey(s)) > 3 {
				add(x.start, coverKey(s), e)
			}
			if _, s, ok := strings.Cut(n, ": "); ok && len(coverKey(s)) >= 10 { // "The Simpsons: Bart vs. the Space Mutants"
				add(x.end, coverKey(s), e)
			}
			if s := owners.ReplaceAllString(n, ""); s != n {
				add(x.start, coverKey(s), e)
			}
		}
	}
	for k := range x.full {
		x.sorted = append(x.sorted, k)
	}
	sort.Strings(x.sorted)
	return x
}

func (x *coverIndex) find(file, listed string) *entry {
	x.lock.Lock()
	defer x.lock.Unlock()
	k := file + "|" + listed
	e, ok := x.found[k]
	if !ok {
		e = x.search(file, listed)
		x.found[k] = e
	}
	return e
}

func (x *coverIndex) search(file, listed string) *entry {
	platform := "Commodore Amiga"
	if cd32Word.MatchString(file) {
		platform = "Commodore Amiga CD32"
	} else if cdtvWord.MatchString(file) {
		platform = "Commodore CDTV"
	}
	keys := coverKeys(file, listed)
	for _, m := range []map[string][]*entry{x.full, x.start, x.end} {
		for _, k := range keys {
			if l := m[k]; l != nil {
				return bestEntry(l, platform)
			}
		}
	}
	// last try: only one title begins with this name ("Captain Planet" and the Planeteers)
	for _, k := range keys {
		if len(k) < 8 || isDigit(k[len(k)-1]) {
			continue
		}
		var hit []*entry
		n := 0
		for i := sort.SearchStrings(x.sorted, k); i < len(x.sorted) && strings.HasPrefix(x.sorted[i], k); i++ {
			if f := x.sorted[i]; len(f) > len(k) && !isDigit(f[len(k)]) {
				hit = x.full[f]
				n++
			}
		}
		if n == 1 {
			return bestEntry(hit, platform)
		}
	}
	return nil
}

func bestEntry(l []*entry, platform string) *entry {
	score := func(e *entry) int {
		s := min(e.votes, 99999)
		if e.picture() != "" || e.overview != "" {
			s += 400000
		}
		if e.platform == platform {
			s += 200000
		}
		if e.platform == "Commodore Amiga" {
			s += 100000
		}
		return s
	}
	best := l[0]
	for _, e := range l[1:] {
		if score(e) > score(best) {
			best = e
		}
	}
	return best
}

// ---------- the database ----------

// readCoverData goes through 500 MB of simple, flat XML, so it looks for the few fields itself.
func readCoverData(file string, stop func() bool) ([]*entry, error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	f, err := z.Open("Metadata.xml")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	in := bufio.NewScanner(f)
	in.Buffer(make([]byte, 1<<20), 16<<20)
	kinds := []string{"Game", "GameAlternateName", "GameImage"}
	in.Split(func(data []byte, end bool) (int, []byte, error) { // one record: up to a line with a closing tag, two spaces in
		if i := bytes.Index(data, []byte("\n  </")); i >= 0 {
			if j := bytes.IndexByte(data[i+5:], '>'); j >= 0 {
				return i + 5 + j + 1, data[:i+5+j+1], nil
			}
		}
		if end {
			return len(data), nil, nil
		}
		return 0, nil, nil
	})
	byID := map[string]*entry{}
	var all []*entry
	n := 0
	for in.Scan() {
		if n++; n%5000 == 0 && stop() {
			return nil, errStopped
		}
		b := in.Bytes()
		kind := string(b[bytes.LastIndex(b, []byte("</"))+2 : len(b)-1])
		if !slices.Contains(kinds, kind) {
			continue
		}
		get := func(tag string) string {
			i := bytes.Index(b, []byte("<"+tag+">"))
			if i < 0 {
				return ""
			}
			v := b[i+len(tag)+2:]
			j := bytes.IndexByte(v, '<')
			if j < 0 {
				return ""
			}
			return strings.TrimSpace(html.UnescapeString(string(v[:j])))
		}
		id := get("DatabaseID")
		if kind == "Game" {
			p := get("Platform")
			if p != "Commodore Amiga" && p != "Commodore Amiga CD32" && p != "Commodore CDTV" {
				continue
			}
			e := &entry{name: get("Name"), platform: p, overview: get("Overview"), year: get("ReleaseYear"), date: get("ReleaseDate"), maker: get("Publisher"), genre: get("Genres")}
			if e.maker == "" {
				e.maker = get("Developer")
			}
			e.votes, _ = strconv.Atoi(get("CommunityRatingCount"))
			byID[id] = e
			all = append(all, e)
		} else if e := byID[id]; e == nil {
			continue
		} else if kind == "GameImage" {
			e.pics = append(e.pics, [3]string{get("Type"), get("Region"), get("FileName")})
		} else if s := get("AlternateName"); s != "" {
			e.other = append(e.other, s)
		}
	}
	if in.Err() == nil && len(all) == 0 {
		return nil, errors.New("the database has a form that this version doesn't know")
	}
	return all, in.Err()
}

var (
	pictureKinds   = []string{"Box - Front", "Box - Front - Reconstructed", "Fanart - Box - Front", "Screenshot - Game Title", "Screenshot - Gameplay"}
	pictureRegions = []string{"United Kingdom", "Europe", "World", "", "North America", "United States"}
)

func (e *entry) picture() string { return e.pictureOf(pictureKinds) }

func (e *entry) pictureOf(kinds []string) string { // the first kind is the best
	best, score := "", 1<<30
	for _, p := range e.pics {
		k, r := slices.Index(kinds, p[0]), slices.Index(pictureRegions, p[1])
		if k < 0 || !pictureName.MatchString(p[2]) {
			continue
		}
		if r < 0 {
			r = 9
		}
		if s := k*10 + r; s < score {
			score, best = s, p[2]
		}
	}
	return best
}

// screenshots: up to two of the game itself, or else its title
func (e *entry) screenshots() (l []string) {
	for _, p := range e.pics {
		if p[0] == pictureKinds[4] && pictureName.MatchString(p[2]) && !slices.Contains(l, p[2]) && len(l) < len(shotEnds) {
			l = append(l, p[2])
		}
	}
	if p := e.pictureOf(pictureKinds[3:4]); len(l) == 0 && p != "" {
		l = []string{p}
	}
	return
}

func (e *entry) when() string {
	d, err := time.Parse("2006-01-02", e.date[:min(10, len(e.date))])
	if err != nil || e.year != "" && e.year != strconv.Itoa(d.Year()) {
		return e.year
	}
	if d.Day() == 1 && d.Month() == 1 { // means "only the year is known"
		return strconv.Itoa(d.Year())
	}
	return d.Format("2 January 2006")
}

func brief(s string) string { // whole sentences, up to about 300 letters
	s = strings.TrimSpace(spaces.ReplaceAllString(s, " "))
	out, from := "", 0
	add := func(t string) bool {
		if out != "" && len(out)+len(t) > 300 {
			return false
		}
		if out != "" {
			out += " "
		}
		out += t
		return true
	}
	for i := 1; i+1 < len(s); i++ {
		if s[i] != ' ' || !(isUpper(s[i+1]) || isDigit(s[i+1]) || s[i+1] == '"' || s[i+1] == '\'') {
			continue
		}
		p := i - 1
		if strings.IndexByte(`"')`, s[p]) >= 0 && p > 0 {
			p--
		}
		if strings.IndexByte(".!?", s[p]) < 0 {
			continue
		}
		if !add(s[from:i]) {
			return out
		}
		from = i + 1
	}
	add(s[from:])
	if len(out) > 320 {
		i := strings.LastIndexByte(out[:310], ' ')
		if i <= 0 {
			i = 310
		}
		out = strings.TrimRight(strings.ToValidUTF8(out[:i], ""), ",; ") + "..."
	}
	return out
}

func (e *entry) note() string {
	var l []string
	for _, s := range []string{e.when(), e.maker, strings.ReplaceAll(e.genre, ";", ",")} {
		if s != "" {
			l = append(l, s)
		}
	}
	return strings.Join(l, "  \u00b7  ") + "\r\n" + brief(e.overview) + "\r\n"
}

// ---------- the web and the pictures ----------

var web = &http.Client{Timeout: 30 * time.Minute}

func fetch(url string) (*http.Response, error) {
	q, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "GameLauncherStickManager/"+version)
	r, err := web.Do(q)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, fmt.Errorf("the site answered %s", r.Status)
	}
	return r, nil
}

func fetchData(to string, tell func(func(*CoverState)), stop func() bool) error {
	r, err := fetch(coverData)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	tell(func(s *CoverState) { s.All = max(r.ContentLength, 0) })
	out, err := os.Create(to + ".part")
	if err != nil {
		return err
	}
	defer os.Remove(to + ".part")
	defer out.Close()
	buf := make([]byte, 1<<17)
	var got int64
	for {
		if stop() {
			return errStopped
		}
		n, e := r.Body.Read(buf)
		if _, err := out.Write(buf[:n]); err != nil {
			return err
		}
		got += int64(n)
		tell(func(s *CoverState) { s.Done = got })
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if r.ContentLength > 0 && got != r.ContentLength {
		return errors.New("the download stopped early")
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Rename(to+".part", to)
}

func fetchPicture(name string, w, h int) ([]byte, error) {
	r, err := fetch(coverPictures + name)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 40<<20))
	if err != nil {
		return nil, err
	}
	return smallPicture(b, w, h)
}

// smallPicture makes a picture fit in w by h. The THEA1200 loads small ones quickly.
func smallPicture(b []byte, w, h int) ([]byte, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if c.Width < 1 || c.Height < 1 || c.Width*c.Height > 60_000_000 {
		return nil, errors.New("the picture is too large")
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	w0, h0 := im.Bounds().Dx(), im.Bounds().Dy()
	src := image.NewRGBA(image.Rect(0, 0, w0, h0))
	draw.Draw(src, src.Bounds(), image.NewUniform(color.RGBA{16, 20, 28, 255}), image.Point{}, draw.Src)
	draw.Draw(src, src.Bounds(), im, im.Bounds().Min, draw.Over)
	k := min(1, float64(w)/float64(w0), float64(h)/float64(h0))
	if k < 1 {
		src = shrink(src, max(1, int(float64(w0)*k)), max(1, int(float64(h0)*k)))
	}
	var o bytes.Buffer
	err = jpeg.Encode(&o, src, &jpeg.Options{Quality: 88})
	return o.Bytes(), err
}

// shrink: every new pixel is the average of the area it covers
func shrink(s *image.RGBA, w, h int) *image.RGBA {
	w0, h0 := s.Rect.Dx(), s.Rect.Dy()
	mid := make([]float32, w*h0*3)
	pass := func(n0, n int, each func(to, from int, part float32)) {
		r := float64(n0) / float64(n)
		for i := 0; i < n; i++ {
			a, b := float64(i)*r, float64(i+1)*r
			for j := int(a); j < n0 && float64(j) < b; j++ {
				if p := (min(b, float64(j+1)) - max(a, float64(j))) / r; p > 0 {
					each(i, j, float32(p))
				}
			}
		}
	}
	pass(w0, w, func(to, from int, p float32) {
		for y := 0; y < h0; y++ {
			f, t := s.Pix[y*s.Stride+from*4:], mid[(y*w+to)*3:]
			t[0] += float32(f[0]) * p
			t[1] += float32(f[1]) * p
			t[2] += float32(f[2]) * p
		}
	})
	sum := make([]float32, w*h*3)
	pass(h0, h, func(to, from int, p float32) {
		f, t := mid[from*w*3:(from+1)*w*3], sum[to*w*3:(to+1)*w*3]
		for x := range t {
			t[x] += f[x] * p
		}
	})
	d := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		for c := 0; c < 3; c++ {
			d.Pix[i*4+c] = uint8(min(255, sum[i*3+c]+0.5))
		}
		d.Pix[i*4+3] = 255
	}
	return d
}

// ---------- the stick ----------

func fileNames(dir string) map[string]bool {
	m := map[string]bool{}
	list, _ := os.ReadDir(dir)
	for _, e := range list {
		m[strings.ToLower(e.Name())] = true
	}
	return m
}

type want struct {
	file              string
	pic, notes, shots bool // still needed
}

// wantCovers: the games on the stick without a cover, details or screenshots. The launcher looks in Covers and next to the game.
func wantCovers(stick string, games []*Game) (l []want) {
	covers := fileNames(filepath.Join(stick, "Covers"))
	near := map[string]map[string]bool{}
	seen := map[string]bool{}
	for _, g := range games {
		f := strings.ToLower(g.File)
		if seen[f] {
			continue
		}
		seen[f] = true
		if near[g.Dir] == nil {
			near[g.Dir] = fileNames(g.Dir)
		}
		has := func(e string) bool { return covers[f+e] || near[g.Dir][f+e] }
		hasPicture := func(s string) bool {
			return slices.ContainsFunc(pictureEnds, func(e string) bool { return has(s + e) })
		}
		// many games have only one screenshot, so the first one counts for both
		if w := (want{g.File, !hasPicture(""), !has(".nfo"), !hasPicture(shotEnds[0])}); w.pic || w.notes || w.shots {
			l = append(l, w)
		}
	}
	return
}

// pictureJob: pictures to fetch once, for one game or for several versions of it
type pictureJob struct {
	pics, ends []string // each picture, and what follows the game's name in its file
	to         []string
	w, h       int
	shots      bool
}

func addFile(path string, b []byte) error {
	if _, err := os.Lstat(path); err == nil {
		return nil // never replace what is there
	}
	if err := os.WriteFile(path+".part", b, 0o644); err != nil {
		os.Remove(path + ".part")
		return err
	}
	return os.Rename(path+".part", path)
}

func runCovers(stick, home string, todo []want, names map[string]string, loaded func(*coverIndex), tell func(func(*CoverState)), stop func() bool) {
	fail := func(s string, err error) {
		tell(func(c *CoverState) {
			if err == errStopped {
				c.Stopped = true
			} else {
				c.Error = s + ": " + plainError(err)
			}
		})
	}
	step := func(s string, all int) { tell(func(c *CoverState) { c.Step, c.Done, c.All = s, 0, int64(all) }) }
	index, err := freshIndex(home, tell, stop)
	if err != nil {
		tell(func(c *CoverState) { c.fail(err) })
		return
	}
	loaded(index)
	covers := filepath.Join(stick, "Covers")
	if err := os.MkdirAll(covers, 0o755); err != nil {
		fail("The folder Covers could not be made", err)
		return
	}
	var missing []string
	covering, showing := map[string]*pictureJob{}, map[string]*pictureJob{} // by the first picture
	var order, later []*pictureJob
	step("Writing dates and descriptions", len(todo))
	for _, w := range todo {
		if stop() {
			fail("", errStopped)
			return
		}
		tell(func(c *CoverState) { c.Done++ })
		e := index.find(w.file, names[strings.ToLower(w.file)])
		if e == nil {
			missing = append(missing, w.file)
			continue
		}
		to := filepath.Join(covers, w.file)
		if w.notes {
			if err := addFile(to+".nfo", []byte(e.note())); err != nil {
				fail("The stick could not be written", err)
				return
			}
			tell(func(c *CoverState) { c.Notes++ })
		}
		if l := e.screenshots(); w.shots && len(l) > 0 {
			j := showing[l[0]]
			if j == nil {
				j = &pictureJob{w: shotW, h: shotH, shots: true}
				for i := len(l) - 1; i >= 0; i-- { // the first one last: when it's there, the game has them all
					j.pics, j.ends = append(j.pics, l[i]), append(j.ends, shotEnds[i]+".jpg")
				}
				showing[l[0]] = j
				later = append(later, j)
			}
			j.to = append(j.to, to)
		}
		if !w.pic {
			continue
		}
		p := e.picture()
		if p == "" {
			missing = append(missing, w.file+"   (details found, but no picture)")
			continue
		}
		j := covering[p]
		if j == nil {
			j = &pictureJob{pics: []string{p}, ends: []string{".jpg"}, w: coverW, h: coverH}
			covering[p] = j
			order = append(order, j)
		}
		j.to = append(j.to, to)
	}
	order = append(order, later...) // the covers first
	step("Downloading covers and screenshots", len(order))
	var lock sync.Mutex
	var wg sync.WaitGroup
	next, row := 0, 0
	var last error
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				lock.Lock()
				if next == len(order) || row >= 8 || stop() {
					lock.Unlock()
					return
				}
				j := order[next]
				next++
				lock.Unlock()
				var got [][]byte
				var err error
				for _, p := range j.pics {
					b, e := fetchPicture(p, j.w, j.h)
					if e != nil && !stop() {
						time.Sleep(time.Second)
						b, e = fetchPicture(p, j.w, j.h)
					}
					if err = e; e != nil {
						break
					}
					got = append(got, b)
				}
				lock.Lock()
				added := 0
				for _, to := range j.to {
					for i := 0; i < len(got) && err == nil; i++ {
						err = addFile(to+j.ends[i], got[i])
					}
					if err == nil {
						added++
						continue
					}
					what := "picture"
					if j.shots {
						what = "screenshots"
					}
					missing = append(missing, filepath.Base(to)+"   (the "+what+" could not be downloaded or saved; try again)")
				}
				if err != nil {
					row++
					last = err
				} else {
					row = 0
				}
				lock.Unlock()
				tell(func(c *CoverState) {
					c.Done++
					if j.shots {
						c.Shots += added
					} else {
						c.Pictures += added
					}
				})
			}
		}()
	}
	wg.Wait()
	sort.Strings(missing)
	tell(func(c *CoverState) { c.Missing = missing })
	if row >= 8 {
		fail("Stopped after several errors in a row. The last one", last)
	} else if stop() {
		fail("", errStopped)
		return
	}
	list := filepath.Join(covers, "Not found.txt")
	if len(missing) > 0 {
		os.WriteFile(list, []byte(strings.Join(missing, "\r\n")+"\r\n"), 0o644)
	} else {
		os.Remove(list)
	}
}
