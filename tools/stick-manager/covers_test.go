package main

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestCoverNames(t *testing.T) {
	all := []*entry{
		{name: "Turrican II: The Final Fight", platform: "Commodore Amiga"},
		{name: "The Addams Family", platform: "Commodore Amiga"},
		{name: "Captain Planet and the Planeteers", platform: "Commodore Amiga"},
		{name: "Pokémon Quest", platform: "Commodore Amiga"},
		{name: "Zool", platform: "Commodore Amiga"},
		{name: "The Simpsons: Bart vs. the Space Mutants", platform: "Commodore Amiga"},
		{name: "Zool", platform: "Commodore Amiga CD32"},
	}
	x := newCoverIndex(all)
	for file, want := range map[string]*entry{
		"Turrican2_v1.4_0123":                      all[0],
		"Turrican II (1991)(Rainbow Arts)[cr FLT]": all[0],
		"Addams Family, The (1992)(Ocean)":         all[1],
		"CaptainPlanet_v1.0":                       all[2],
		"Pokemon Quest (1990)(X)":                  all[3],
		"Zool_v1.0_CD32":                           all[6],
		"Zool_v1.2_AGA":                            all[4],
		"BartVsTheSpaceMutants_v1.1_1Disk_0884":    all[5],
		"Nothing Like It (1990)(X)":                nil,
	} {
		if got := x.find(file, ""); got != want {
			t.Errorf("%s: %+v (%v)", file, got, coverKeys(file, ""))
		}
	}
	if k := coverKeys("Falcon&MissionDisks_v1.0", "Falcon & Mission Disks"); !slices.Contains(k, "falcon") {
		t.Error(k)
	}
	if b := brief("One. Two! \"Three.\" four. " + strings.Repeat("Word ", 80) + "end. Last."); b != "One. Two! \"Three.\" four." {
		t.Error(b)
	}
	e := entry{date: "1991-05-03", year: "1991", maker: "Rainbow Arts", genre: "Action; Shooter", overview: "Good."}
	if n := e.note(); n != "3 May 1991  ·  Rainbow Arts  ·  Action, Shooter\r\nGood.\r\n" {
		t.Errorf("%q", n)
	}
}

func TestScreenshots(t *testing.T) {
	var im bytes.Buffer
	png.Encode(&im, image.NewRGBA(image.Rect(0, 0, 1280, 1024)))
	var lock sync.Mutex
	asked := map[string]int{}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		asked[r.URL.Path]++
		lock.Unlock()
		if r.URL.Path == "/bad.png" {
			http.NotFound(w, r)
			return
		}
		w.Write(im.Bytes())
	}))
	defer site.Close()
	was := coverPictures
	coverPictures = site.URL + "/"
	defer func() { coverPictures = was }()

	home, stick := t.TempDir(), t.TempDir()
	game := func(name string, pics ...[3]string) *entry {
		return &entry{name: name, platform: "Commodore Amiga", year: "1992", overview: "Good.", pics: pics}
	}
	shot := func(f string) [3]string { return [3]string{"Screenshot - Gameplay", "", f} }
	title := [3]string{"Screenshot - Game Title", "", "title.png"}
	if err := saveIndex(home, []*entry{
		game("Zool", [3]string{"Box - Front", "", "box.png"}, title, shot("a.png"), shot("b.png"), shot("c.png")),
		game("Alien", title), game("Lemmings", shot("one.png")), game("Gods", shot("ok.png"), shot("bad.png")), game("Lotus"),
	}); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"Zool_v1.0", "Zool_v1.1", "Alien_v1.0", "Lemmings_v1.0", "Gods_v1.0", "Lotus_v1.0"} {
		put(t, stick+"/WHDLoad/"+f+".lha", "x")
	}
	put(t, stick+"/Covers/Lemmings_v1.0.screenshot1.png", "mine")
	run := func() (s CoverState) {
		_, there := readStick(stick, nil)
		runCovers(stick, home, wantCovers(stick, there), nil, func(*coverIndex) {}, func(f func(*CoverState)) { lock.Lock(); f(&s); lock.Unlock() }, func() bool { return false })
		return
	}
	s := run()
	have := fileNames(filepath.Join(stick, "Covers"))
	for f, want := range map[string]bool{"zool_v1.0.jpg": true, "zool_v1.0.screenshot1.jpg": true, "zool_v1.0.screenshot2.jpg": true, "zool_v1.0.screenshot3.jpg": false,
		"zool_v1.1.screenshot1.jpg": true, "alien_v1.0.screenshot1.jpg": true, "alien_v1.0.screenshot2.jpg": false, "lemmings_v1.0.screenshot1.jpg": false,
		"gods_v1.0.screenshot1.jpg": false, "gods_v1.0.screenshot2.jpg": false, "lotus_v1.0.screenshot1.jpg": false} {
		if have[f] != want {
			t.Error(f, have[f])
		}
	}
	if s.Shots != 3 || asked["/a.png"] != 1 || asked["/c.png"] != 0 || !slices.ContainsFunc(s.Missing, func(m string) bool { return strings.HasPrefix(m, "Gods_v1.0   (the screenshots") }) {
		t.Errorf("%+v %v", s, asked)
	}
	b, _ := os.ReadFile(filepath.Join(stick, "Covers", "Zool_v1.0.screenshot1.jpg"))
	if c, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width != 640 || c.Height != 512 {
		t.Error(c, err)
	}
	if run(); asked["/a.png"] != 1 { // what is there isn't fetched again
		t.Error(asked)
	}
}
