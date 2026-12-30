package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Is there a newer Companion, or a newer Amiga Game Manager for the stick? Both numbers come from the source of the
// newest release: the files VERSION and tools/stick-manager/VERSION at its tag. Releases before Companion 0.14 lack the second.

var ( // variables for the tests
	releaseAPI   = "https://api.github.com/repos/Alan-Mason/Amiga_Game_Manager/releases/latest"
	releaseFiles = "https://raw.githubusercontent.com/Alan-Mason/Amiga_Game_Manager/"
	releasePage  = "https://github.com/Alan-Mason/Amiga_Game_Manager/releases/"
)

const stickZip = "amiga-game-manager.zip"

var testZip []byte // only in a build for testing, see testzip.go

func testRelease() (*Release, error) {
	s := sha256.Sum256(testZip)
	r := &Release{sum: hex.EncodeToString(s[:])}
	files, _, err := unpack(testZip, r.sum)
	for _, f := range files {
		if f.name == "AGM Data/launcher" {
			r.stick = programVersion(f.body)
		}
	}
	if err == nil && r.stick == "" {
		err = errors.New("the test version has no number")
	}
	return r, err
}

// zip gets the files for the stick.
func (r *Release) zip() ([]byte, error) {
	if testZip != nil {
		return testZip, nil
	}
	return getAll(releasePage+"download/"+r.tag+"/"+stickZip, 64<<20)
}

type Release struct {
	tag       string
	companion string // empty if the release doesn't say
	stick     string
	sum       string // SHA-256 of the zip for the stick, as GitHub gives it
}

var (
	tagForm    = regexp.MustCompile(`^v\d+(\.\d+)+$`)
	numberForm = regexp.MustCompile(`^\d+(\.\d+)+$`)
	inProgram  = regexp.MustCompile(`\x00Amiga Game Manager (\d+(?:\.\d+)+[\w.-]*)\x00`)
)

// newer: is version a newer than b? A test version, such as 0.26-test, comes before the version it is for. 0.26-test-5 is newer than 0.26-test-4.
func newer(a, b string) bool {
	split := func(s string) (n []int, test bool) {
		s, _, test = strings.Cut(s, "-")
		for _, p := range strings.Split(s, ".") {
			i, _ := strconv.Atoi(p)
			n = append(n, i)
		}
		return
	}
	x, xt := split(a)
	y, yt := split(b)
	for i := range max(len(x), len(y)) {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			return p > q
		}
	}
	if xt && yt {
		last := func(s string) int { n, _ := strconv.Atoi(s[strings.LastIndex(s, "-")+1:]); return n }
		return last(a) > last(b)
	}
	return yt && !xt
}

func getAll(url string, limit int64) ([]byte, error) {
	q, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("User-Agent", "AmigaGameManagerCompanion/"+version)
	r, err := (&http.Client{Timeout: 2 * time.Minute}).Do(q)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("the site answered %s", r.Status)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = errors.New("the download is too large")
	}
	return b, err
}

func latestRelease() (*Release, error) {
	if testZip != nil {
		return testRelease()
	}
	b, err := getAll(releaseAPI, 1<<20)
	if err != nil {
		return nil, err
	}
	var in struct {
		Tag    string `json:"tag_name"`
		Assets []struct{ Name, Digest string }
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	if !tagForm.MatchString(in.Tag) {
		return nil, errors.New("the newest release has an unknown kind of number")
	}
	number := func(file string) string {
		b, err := getAll(releaseFiles+in.Tag+"/"+file, 1000)
		if s := strings.TrimSpace(string(b)); err == nil && numberForm.MatchString(s) {
			return s
		}
		return ""
	}
	r := &Release{tag: in.Tag, companion: number("tools/stick-manager/VERSION"), stick: number("VERSION")}
	if r.stick == "" {
		return nil, errors.New("the newest release doesn't say which version it is")
	}
	for _, a := range in.Assets {
		if a.Name == stickZip {
			r.sum, _ = strings.CutPrefix(a.Digest, "sha256:")
		}
	}
	return r, nil
}

// checkUpdates asks once, in the background. Without internet the page only says, in small print, that it couldn't.
func (a *App) checkUpdates() {
	a.mu.Lock()
	off := a.set.NoUpdates
	a.mu.Unlock()
	if off {
		return
	}
	r, err := latestRelease()
	a.mu.Lock()
	a.latest, a.checked = r, err == nil
	a.news++
	a.mu.Unlock()
}

// updates: what the page shows. The caller holds the lock.
func (a *App) updates() map[string]any {
	m := map[string]any{"on": !a.set.NoUpdates, "checked": a.checked, "app": "", "stick": ""}
	if r := a.latest; r != nil && !a.set.NoUpdates {
		if numberForm.MatchString(version) && r.companion != "" && newer(r.companion, version) {
			m["app"] = r.companion
		}
		m["stick"] = r.stick
	}
	return m
}

// programVersion finds the number in the program for the THEA1200, which is what runs. People may not have copied READ ME.txt.
func programVersion(b []byte) string {
	if m := inProgram.FindSubmatch(b); m != nil {
		return string(m[1])
	}
	return ""
}

func stickVersion(stick string) string {
	b, _ := os.ReadFile(filepath.Join(stick, "AGM Data", "launcher"))
	return programVersion(b)
}

// openRelease opens the download for this computer, or the text of the release, in the user's own browser.
func (a *App) openRelease(what string) error {
	a.mu.Lock()
	r := a.latest
	a.mu.Unlock()
	if r == nil {
		return bad{"The newest version isn't known yet."}
	}
	file := map[string]string{"windows": "Windows.exe", "darwin": "Mac.dmg", "linux": "Linux.tar.gz"}[runtime.GOOS]
	url := releasePage + "tag/" + r.tag
	if what == "download" && file != "" {
		url = releasePage + "download/" + r.tag + "/Amiga-Game-Manager-Companion-" + file
	}
	var err error
	switch runtime.GOOS {
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = exec.Command("xdg-open", url).Start()
	}
	if err != nil {
		return bad{"Your browser could not be opened. The address is " + url}
	}
	return nil
}

// updateStick downloads the newest program, checks it, and puts it on the stick. It returns the new version.
func (a *App) updateStick() (string, error) {
	a.mu.Lock()
	r, stick := a.latest, a.set.Stick
	err := a.idle()
	switch {
	case err != nil:
	case r == nil || r.sum == "":
		err = bad{"The newest version can't be checked now, so nothing was changed. Try again later."}
	case stick == "" || !isDir(stick):
		err = bad{"The stick isn't there. Put it in, or choose it again."}
	case stickVersion(stick) == "" || !newer(r.stick, stickVersion(stick)):
		err = bad{"There is nothing to update on this stick."}
	}
	if err != nil {
		a.mu.Unlock()
		return "", err
	}
	a.updating = true
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.updating = false; a.news++; a.mu.Unlock() }()

	b, err := r.zip()
	if err != nil {
		return "", bad{"The new version could not be downloaded, so nothing was changed: " + err.Error()}
	}
	files, err := readUpdate(b, r)
	if err != nil {
		return "", bad{"The download isn't right, so nothing was changed: " + err.Error()}
	}
	if b, err := os.ReadFile(filepath.Join(stick, readMe)); err == nil && !bytes.Contains(bytes.ToUpper(b), []byte("AMIGA GAME MANAGER")) {
		files = slices.DeleteFunc(files, func(f newFile) bool { return f.name == readMe }) // it's someone's own
	}
	if started, err := putUpdate(stick, files); err != nil {
		s := "Nothing was changed. The new version "
		if started {
			s = "Only part of the new version is on the stick. Your games and saves are still there. Update again before you use the stick. A file "
		}
		return "", bad{s + copyError(err)}
	}
	return r.stick, nil
}

type newFile struct {
	name string // with slashes, from the top of the stick
	body []byte
}

// readUpdate checks the zip and takes from it what an update replaces: the files in AGM Data, and READ ME.txt. The rest of
// the zip is for a new stick. What the user made (saves, favourites, settings, WHDLoad) isn't in the zip, so it stays.
func readUpdate(b []byte, r *Release) ([]newFile, error) {
	all, _, err := unpack(b, r.sum)
	if err != nil {
		return nil, err
	}
	var files, last []newFile
	for _, n := range all {
		if !strings.HasPrefix(n.name, "AGM Data/") && n.name != "READ ME.txt" {
			continue
		}
		if n.name == "AGM Data/launcher" { // the last one: until it is replaced, the stick counts as not updated
			if v := programVersion(n.body); v != r.stick {
				return nil, fmt.Errorf("it has version %q, not %s", v, r.stick)
			}
			last = append(last, n)
		} else {
			files = append(files, n)
		}
	}
	if len(last) != 1 {
		return nil, errors.New("the program is not in it")
	}
	return append(files, last...), nil
}

// putUpdate writes all new files beside the old ones first, and only then puts them in place. started: some are in place.
func putUpdate(stick string, files []newFile) (started bool, err error) {
	var ready []string
	defer func() {
		for _, p := range ready {
			os.Remove(p + ".new") // gone already when all went well
		}
	}()
	for _, f := range files {
		p := filepath.Join(stick, filepath.FromSlash(f.name))
		if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, f.body) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return false, err
		}
		ready = append(ready, p)
		out, err := os.OpenFile(p+".new", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return false, err
		}
		_, err = out.Write(f.body)
		err = errors.Join(err, out.Sync(), out.Close())
		if err != nil {
			return false, err
		}
		if b, err := os.ReadFile(p + ".new"); err != nil || !bytes.Equal(b, f.body) {
			return false, errors.Join(err, errors.New("it reads back differently"))
		}
	}
	for _, p := range ready {
		os.Chmod(p, 0o755) // Windows can't replace a read-only file
		if err := os.Rename(p+".new", p); err != nil {
			return started, err
		}
		started = true
	}
	return started, nil
}
