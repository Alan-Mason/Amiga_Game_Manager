package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func program(v string) string {
	return "\x7fELF\x00Amiga Game Manager " + v + "\x00Amiga Game Manager %s\x00"
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.27", "0.26", true}, {"0.26", "0.27", false}, {"0.26", "0.26", false}, {"0.100", "0.26", true}, {"0.26.1", "0.26", true}, {"0.26.0", "0.26", false}, {"1.0", "0.99", true}, {"0.26", "0.26-test2", true}, {"0.26-test2", "0.26", false}, {"0.26-test-5", "0.26-test-4", true}, {"0.26-test-4", "0.26-test-5", false}, {"0.26-test-10", "0.26-test-9", true}, {"0.26-test", "0.26-test", false}, {"0.27-test-1", "0.26-test-4", true}} {
		if newer(c.a, c.b) != c.want {
			t.Error(c)
		}
	}
}

// site stands in for GitHub, with one release
type site struct {
	tag, stick, companion, sum string
	zip                        []byte
	asked                      int
}

func (s *site) start(t *testing.T) {
	w := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.asked++
		switch r.URL.Path {
		case "/latest":
			fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":"other"},{"name":"amiga-game-manager.zip","digest":"sha256:%s"}]}`, s.tag, s.sum)
		case "/raw/" + s.tag + "/VERSION":
			fmt.Fprintln(w, s.stick)
		case "/raw/" + s.tag + "/tools/stick-manager/VERSION":
			if s.companion == "" {
				http.NotFound(w, r)
			}
			fmt.Fprintln(w, s.companion)
		case "/releases/download/" + s.tag + "/amiga-game-manager.zip":
			w.Write(s.zip)
		default:
			http.NotFound(w, r)
		}
	}))
	a, b, c, v := releaseAPI, releaseFiles, releasePage, version
	releaseAPI, releaseFiles, releasePage, version = w.URL+"/latest", w.URL+"/raw/", w.URL+"/releases/", "0.14"
	t.Cleanup(func() { w.Close(); releaseAPI, releaseFiles, releasePage, version = a, b, c, v })
}

func (s *site) pack(files ...string) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	z.Create("AGM Data/")
	for i := 0; i < len(files); i += 2 {
		w, _ := z.Create(files[i])
		w.Write([]byte(files[i+1]))
	}
	z.Close()
	s.zip, s.sum = b.Bytes(), fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))
}

func contents(t *testing.T, dir string) map[string]string {
	m := map[string]string{}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			r, _ := filepath.Rel(dir, p)
			m[filepath.ToSlash(r)] = string(b)
		}
		return nil
	})
	return m
}

func TestUpdateStick(t *testing.T) {
	stick := t.TempDir()
	old := map[string]string{
		"AGM Data/launcher": program("0.25"), "AGM Data/run.sh": "old", "AGM Data/text.ttf": "font", "READ ME.txt": "AMIGA GAME MANAGER 0.25",
		"AGM Data/my games.txt": "favourites", "AGM Data/Saved games/Zool/1.state": "save", "AGM Data/Saved disks/X/disk1.adf": "disk",
		"AGM Data/WHDLoad/WHDLoad": "newer WHDLoad", "AGM Data/log.txt": "log", "WHDLoad/Zool.lha": "game", "Covers/Zool.png": "cover",
		"thea1200_system.hdf": "my own", "Amiga Game Manager.adf": "disk",
	}
	reset := func() {
		for f, b := range old {
			os.Chmod(filepath.Join(stick, f), 0o644)
			put(t, filepath.Join(stick, f), b)
		}
		os.Chmod(filepath.Join(stick, "READ ME.txt"), 0o444)
	}
	reset()
	s := &site{tag: "v0.27", stick: "0.27", companion: "0.15"}
	s.start(t)
	good := []string{"AGM Data/launcher", program("0.27"), "AGM Data/run.sh", "new", "AGM Data/text.ttf", "font", "AGM Data/licences/new.txt", "new", "READ ME.txt", "new",
		"thea1200_system.hdf", "for a new stick", "Amiga Game Manager.adf", "for a new stick"}
	s.pack(good...)
	a := newApp(t.TempDir())
	a.set.Stick = stick
	a.checkUpdates()
	st := a.state()
	if u := st["updates"].(map[string]any); u["app"] != "0.15" || u["stick"] != "0.27" || st["stick"].(map[string]any)["old"] != true || st["stick"].(map[string]any)["version"] != "0.25" {
		t.Fatal(st)
	}

	// whatever is wrong with the download, the stick stays as it is
	same := func(why string) {
		t.Helper()
		if _, err := a.updateStick(); err == nil || !strings.Contains(err.Error(), "othing was changed") {
			t.Error(why, err)
		}
		if got := contents(t, stick); fmt.Sprint(got) != fmt.Sprint(old) {
			t.Error(why, got)
		}
		if a.updating {
			t.Error("still busy")
		}
	}
	zipped := s.zip
	s.zip = zipped[:len(zipped)-9]
	same("cut short")
	s.pack("AGM Data/launcher", program("0.26"))
	a.latest.sum = s.sum
	same("another version")
	s.pack("AGM Data/run.sh", "new")
	a.latest.sum = s.sum
	same("no program")
	s.pack("AGM Data/../../out.txt", "x", "AGM Data/launcher", program("0.27"))
	a.latest.sum = s.sum
	same("outside the stick")
	a.latest.sum = ""
	same("no checksum")
	s.pack(good...)
	a.latest.sum = s.sum
	os.Mkdir(filepath.Join(stick, "AGM Data", "launcher.new"), 0o755) // the last file can't be written
	put(t, filepath.Join(stick, "AGM Data", "launcher.new", "x"), "x")
	if _, err := a.updateStick(); err == nil || !strings.Contains(err.Error(), "Nothing was changed") {
		t.Error(err)
	}
	os.RemoveAll(filepath.Join(stick, "AGM Data", "launcher.new"))
	if got := contents(t, stick); fmt.Sprint(got) != fmt.Sprint(old) {
		t.Error("after a write error", got)
	}
	a.copy.Running = true
	if _, err := a.updateStick(); err == nil {
		t.Error("updated during a copy")
	}
	a.copy.Running = false

	if v, err := a.updateStick(); err != nil || v != "0.27" {
		t.Fatal(v, err)
	}
	want := map[string]string{}
	for f, b := range old {
		want[f] = b
	}
	want["AGM Data/launcher"], want["AGM Data/run.sh"], want["AGM Data/licences/new.txt"], want["READ ME.txt"] = program("0.27"), "new", "new", "new"
	if got := contents(t, stick); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Error(got)
	}
	if st := a.state()["stick"].(map[string]any); st["old"] != false || st["version"] != "0.27" {
		t.Error(st)
	}
	if _, err := a.updateStick(); err == nil {
		t.Error("updated twice")
	}
}

func TestCheckUpdates(t *testing.T) {
	s := &site{tag: "v0.26.1", stick: "0.26"} // a release from before Companion 0.14
	s.start(t)
	a := newApp(t.TempDir())
	a.checkUpdates()
	if u := a.updates(); u["app"] != "" || u["stick"] != "0.26" || u["checked"] != true {
		t.Error(u)
	}
	a.set.NoUpdates = true
	asked := s.asked
	a.checkUpdates()
	if u := a.updates(); s.asked != asked || u["on"] != false || u["stick"] != "" {
		t.Error("asked although it is off", u)
	}
	a.set.NoUpdates = false
	releaseAPI = "http://127.0.0.1:1/"
	a.checkUpdates()
	if u := a.updates(); u["checked"] != false || u["stick"] != "" {
		t.Error("offline", u)
	}
}
