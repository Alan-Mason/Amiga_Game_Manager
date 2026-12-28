package main

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isUpper(c byte) bool { return c >= 'A' && c <= 'Z' }
func isLower(c byte) bool { return c >= 'a' && c <= 'z' }
func isAlpha(c byte) bool { return isUpper(c) || isLower(c) }
func lower(c byte) byte {
	if isUpper(c) {
		return c + 32
	}
	return c
}
func hasFold(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

const diskSep = " _.-"

// diskPart splits "Turrican (Disk 1 of 2)[cr]" into disk 1 of "Turrican[cr]", with the stem "Turrican".
// num is 0 when the name has no disk number. This is the launcher's rule (disk_part in launcher.c): keep them alike.
func diskPart(f string) (base, stem string, num, total int) {
	at := func(i int) byte {
		if i < len(f) {
			return f[i]
		}
		return 0
	}
	skip := func(i int, set string) int {
		for i < len(f) && strings.IndexByte(set, f[i]) >= 0 {
			i++
		}
		return i
	}
	for s := 0; s < len(f); s++ {
		word := 4
		if hasFold(f[s:], "dsk") {
			word = 3
		} else if !hasFold(f[s:], "disk") && !hasFold(f[s:], "disc") {
			continue
		}
		if s > 0 && isAlpha(f[s-1]) && !(isLower(f[s-1]) && f[s] == 'D' && isLower(at(s+1))) {
			continue
		}
		e, n := skip(s+word, diskSep), 0
		if isDigit(at(e)) {
			for i := 0; i < 2 && isDigit(at(e)); i++ {
				n = n*10 + int(f[e]-'0')
				e++
			}
			if isDigit(at(e)) {
				continue
			}
		} else if c := lower(at(e)); c >= 'a' && c <= 'f' && !isAlpha(at(e+1)) && !isDigit(at(e+1)) {
			n = int(c-'a') + 1
			e++
		}
		if n == 0 {
			continue
		}
		total = 0
		if o := skip(e, " "); hasFold(f[o:], "of") {
			if o = skip(o+2, " "); isDigit(at(o)) {
				e = skip(o, "0123456789")
				total, _ = strconv.Atoi(f[o:e])
			}
		}
		if at(e) == ')' || at(e) == ']' {
			e++
		}
		for at(e) == '(' { // "(Data)" and the like name the disk, not the game
			c := strings.IndexByte(f[e:], ')')
			if c < 0 {
				break
			}
			e += c + 1
		}
		a := s
		if a > 0 && (f[a-1] == '(' || f[a-1] == '[') {
			a--
		}
		for a > 0 && strings.IndexByte(diskSep, f[a-1]) >= 0 {
			a--
		}
		if a == 0 {
			break
		}
		return f[:a] + f[e:], f[:a], n, total
	}
	return f, "", 0, 0
}

// pretty: AlienBreed2_v1.2_AGA -> Alien Breed 2. The launcher's rule too.
func pretty(f string) string {
	var b strings.Builder
	for i := 0; i < len(f); i++ {
		c := f[i]
		if c == '_' {
			if i+2 < len(f) && lower(f[i+1]) == 'v' && isDigit(f[i+2]) {
				break
			}
			b.WriteByte(' ')
			continue
		}
		if i > 0 {
			p := f[i-1]
			if isUpper(c) && isLower(p) || isDigit(c) && isAlpha(p) {
				b.WriteByte(' ')
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// Tags is what a file name says about a game.
type Tags struct {
	Marks   []string `json:"marks,omitempty"` // aga cd32 cdtv ntsc demo cracked trained fixed hacked alt bad verified extra
	Langs   []string `json:"langs"`           // "en" when the name says nothing, as both naming schemes intend
	Kick    string   `json:"kick,omitempty"`
	Year    int      `json:"year,omitempty"`
	Maker   string   `json:"maker,omitempty"`
	Version string   `json:"version,omitempty"`
}

func (t *Tags) mark(m string) {
	if !slices.Contains(t.Marks, m) {
		t.Marks = append(t.Marks, m)
	}
}
func (t *Tags) lang(l string) {
	if !slices.Contains(t.Langs, l) {
		t.Langs = append(t.Langs, l)
	}
}

// Country codes that show the language when no language is given
var countryLang = map[string]string{"DE": "de", "AT": "de", "FR": "fr", "IT": "it", "ES": "es", "PL": "pl", "NL": "nl", "DK": "da", "SE": "sv",
	"FI": "fi", "NO": "no", "CZ": "cs", "GR": "el", "HU": "hu", "PT": "pt", "TR": "tr", "HR": "hr", "RU": "ru", "GB": "en", "US": "en", "AU": "en"}

// WHDLoad names have a short form of their own: _De, _Fr, _Dk
var whdLang = map[string]string{"En": "en", "De": "de", "Fr": "fr", "It": "it", "Es": "es", "Sp": "es", "Pl": "pl", "Nl": "nl", "Dk": "da", "Da": "da", "Se": "sv",
	"Sv": "sv", "Fi": "fi", "No": "no", "Cz": "cs", "Cs": "cs", "Gr": "el", "Hu": "hu", "Pt": "pt", "Tr": "tr", "Hr": "hr", "Ru": "ru"}
var isoLang = func() map[string]bool {
	m := map[string]bool{}
	for _, l := range whdLang {
		m[l] = true
	}
	return m
}()

func nameLang(w string) string {
	if isoLang[w] {
		return w
	}
	return whdLang[w]
}

var whdVersion = regexp.MustCompile(`_[vV]([0-9][0-9A-Za-z.\-]*)`)

func whdTags(file string) Tags {
	var t Tags
	rest := ""
	if m := whdVersion.FindStringSubmatchIndex(file); m != nil {
		t.Version, rest = file[m[2]:m[3]], file[m[1]:]
	} else if i := strings.IndexByte(file, '_'); i >= 0 {
		rest = file[i:]
	}
	for _, w := range strings.FieldsFunc(rest, func(r rune) bool { return r == '_' || r == '&' }) {
		switch u := strings.ToUpper(w); u {
		case "AGA", "CD32", "CDTV", "NTSC":
			t.mark(strings.ToLower(u))
		case "A1200VERSION":
			t.mark("aga")
		case "BETA", "DEMO", "PREVIEW", "PRERELEASE":
			t.mark("demo")
		case "HACK":
			t.mark("hacked")
		}
		var langs []string // "_De", or several as in "_EnFrDe"
		for i := 0; i < len(w); i += 2 {
			l := ""
			if i+2 <= len(w) {
				l = whdLang[w[i:i+2]]
			}
			if l == "" {
				langs = nil
				break
			}
			langs = append(langs, l)
		}
		for _, l := range langs {
			t.lang(l)
		}
	}
	if len(t.Langs) == 0 {
		t.Langs = []string{"en"}
	}
	return t
}

var (
	group      = regexp.MustCompile(`\(([^)]*)\)|\[([^\]]*)\]`)
	dateGroup  = regexp.MustCompile(`^(19|20)[0-9xX][0-9xX]?`)
	langGroup  = regexp.MustCompile(`^[A-Za-z][a-z](-[A-Za-z][a-z])*$`) // "(de)", or "(De)" and "(Sp)" in older TOSEC names
	landGroup  = regexp.MustCompile(`^[A-Z]{2}(-[A-Z]{2})*$`)
	multiGroup = regexp.MustCompile(`^M[0-9]+$`)
	flagGroup  = regexp.MustCompile(`^(cr|tr|a|b|f|h|m|o|p|t|u|v|!)[0-9]*( |$)`)
	extraDisk  = regexp.MustCompile(`(?i)^(data|save|docs|installer|serial|addon|update)\b`)
	adfVersion = regexp.MustCompile(`(?i)[ _]v([0-9][0-9A-Za-z.\-]*)`)
	word       = func(w string) *regexp.Regexp { return regexp.MustCompile(`(^|[^A-Za-z])` + w + `([^A-Za-z0-9]|$)`) }
	cd32Word   = word("CD32")
	cdtvWord   = word("CDTV")
	ntscWord   = word("NTSC")
	palWord    = word("PAL")
	agaWord    = word("AGA")
	flagMarks  = map[string]string{"cr": "cracked", "t": "trained", "f": "fixed", "h": "hacked", "m": "hacked", "a": "alt",
		"b": "bad", "o": "bad", "u": "bad", "v": "bad", "!": "verified"}
)

// adfTags reads TOSEC names such as "Turrican II (1991)(Rainbow Arts)(AGA)(de)[cr FLT][t +3]".
// folder: true if only the folder says AGA, which the launcher also goes by.
func adfTags(file, dir string) (t Tags, folder bool) {
	var fromLand []string
	wantMaker := false
	for _, m := range group.FindAllStringSubmatch(file, -1) {
		if s := m[1]; s != "" {
			low := strings.ToLower(s)
			switch {
			case t.Year == 0 && dateGroup.MatchString(s):
				if len(s) >= 4 {
					t.Year, _ = strconv.Atoi(s[:4]) // "199x" stays 0
				}
				wantMaker = true
				continue
			case wantMaker:
				if s != "-" {
					t.Maker = s
				}
			case langGroup.MatchString(s) && nameLang(s[:2]) != "":
				for _, w := range strings.Split(s, "-") {
					if l := nameLang(w); l != "" {
						t.lang(l)
					}
				}
			case landGroup.MatchString(s):
				for _, c := range strings.Split(s, "-") {
					if l := countryLang[c]; l != "" {
						fromLand = append(fromLand, l)
					}
				}
			case multiGroup.MatchString(s):
				t.lang("multi")
			case strings.HasPrefix(low, "demo"), strings.HasPrefix(low, "alpha"), strings.HasPrefix(low, "beta"), low == "preview", low == "pre-release", low == "proto":
				t.mark("demo")
			}
			wantMaker = false
			if strings.HasPrefix(low, "demo") {
				t.mark("demo")
			}
			continue
		}
		s := m[2]
		if hasFold(s, "KS") {
			t.Kick = strings.TrimSpace(s[2:])
		} else if extraDisk.MatchString(s) {
			t.mark("extra")
		} else if f := flagGroup.FindStringSubmatch(s); f != nil {
			if f[1] == "tr" { // "[tr de]": translated
				for _, l := range strings.FieldsFunc(s[len(f[0]):], func(r rune) bool { return r == ' ' || r == '-' }) {
					if nameLang(l) != "" {
						t.lang(nameLang(l))
					}
					break
				}
			} else if k := flagMarks[f[1]]; k != "" {
				t.mark(k)
			}
		}
	}
	if len(t.Langs) == 0 {
		for _, l := range fromLand {
			t.lang(l)
		}
	}
	if len(t.Langs) == 0 {
		t.Langs = []string{"en"}
	}
	if m := adfVersion.FindStringSubmatch(cutTags(file)); m != nil {
		t.Version = m[1]
	}
	if cd32Word.MatchString(file) {
		t.mark("cd32")
	}
	if cdtvWord.MatchString(file) {
		t.mark("cdtv")
	}
	if ntscWord.MatchString(file) && !palWord.MatchString(file) {
		t.mark("ntsc")
	}
	if named := strings.ReplaceAll(file, "[f AGA", ""); agaWord.MatchString(named) || strings.Contains(strings.ToUpper(named), "(A1200") || strings.Contains(strings.ToUpper(named), "(A4000") {
		t.mark("aga")
	} else if t.Kick == "" && agaWord.MatchString(dir) {
		t.mark("aga")
		folder = true
	}
	return t, folder
}

func cutTags(f string) string {
	if i := strings.IndexAny(f, "(["); i > 0 {
		f = f[:i]
	}
	return strings.TrimRight(f, " _-")
}

func adfName(file string) string {
	t := cutTags(file)
	if strings.Contains(t, " ") {
		return strings.ReplaceAll(t, "_", " ")
	}
	return pretty(t)
}

var (
	keyWord  = regexp.MustCompile(`[a-z]+|[0-9]+`)
	keyVer   = regexp.MustCompile(`(?i)[ _]v[0-9].*$`)
	keySmall = map[string]bool{"the": true, "a": true, "an": true, "and": true}
	keyRoman = map[string]string{"ii": "2", "iii": "3", "iv": "4", "v": "5", "vi": "6", "vii": "7", "viii": "8", "ix": "9"}
	keyEnd   = map[string]bool{"aga": true, "ntsc": true, "pal": true, "cd32": true, "cdtv": true, "demo": true}
)

// titleKey is the same for all versions of one game: "Addams Family, The v1.1" and "The Addams Family (AGA)".
func titleKey(name string) string {
	s := cutTags(name)
	s = keyVer.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if r == '\'' || r == '’' {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
	f := strings.Fields(s)
	for len(f) > 1 && keyEnd[f[len(f)-1]] {
		f = f[:len(f)-1]
	}
	k := ""
	for _, w := range keyWord.FindAllString(strings.Join(f, " "), -1) {
		if keySmall[w] {
			continue
		}
		if r := keyRoman[w]; r != "" {
			w = r
		}
		k += w
	}
	if k == "" {
		return strings.ToLower(name)
	}
	return k
}
