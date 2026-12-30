package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEjectOnlySticks(t *testing.T) {
	a := newApp(t.TempDir())
	if err := a.ejectStick(); err == nil || !strings.Contains(err.Error(), "isn't there") {
		t.Error("no stick:", err)
	}
	a.set.Stick = t.TempDir() // on the computer's own disk
	if err := a.ejectStick(); err == nil || !strings.Contains(err.Error(), "isn't a USB stick") {
		t.Error("a folder on the computer:", err)
	}
	if a.ejecting || a.idle() != nil {
		t.Error("still ejecting after it was refused")
	}
	a.copy.Running = true
	if err := a.ejectStick(); err == nil || !strings.Contains(err.Error(), "Wait") {
		t.Error("during a copy:", err)
	}
	a.copy.Running, a.ejecting = false, true
	if a.mayClose() || a.startCopy(nil, false) == nil {
		t.Error("nothing else may start while the stick is being ejected")
	}
}

func TestGamesAfterEject(t *testing.T) {
	mine := &Game{ID: "1", Type: "whd", Name: "Zool", Stick: "yes", Disks: []Disk{{Path: "/games/Zool.lha", Size: 5}}}
	there := &Game{ID: "2", Type: "whd", Name: "Apidya", Source: -1, Stick: "yes", Disks: []Disk{{Path: "/stick/Apidya.lha", Size: 5}}}
	all, on, bare := withStick([]*Game{mine, there}, filepath.Join(t.TempDir(), "gone"), nil)
	if len(all) != 1 || all[0].Name != "Zool" || all[0].Stick != "" || len(on) != 0 || bare != 0 {
		t.Errorf("%+v %v %d", all, on, bare)
	}
}

func TestStickComesAndGoes(t *testing.T) {
	top := t.TempDir()
	stick, away := filepath.Join(top, "stick"), filepath.Join(top, "away")
	os.MkdirAll(filepath.Join(stick, "WHDLoad"), 0o755)
	os.WriteFile(filepath.Join(stick, "WHDLoad", "Zool.lha"), []byte("game!"), 0o644)
	a := newApp(t.TempDir())
	a.set.Stick = stick
	a.games = []*Game{{ID: "1", Type: "whd", Name: "Zool", Disks: []Disk{{Path: "/games/Zool.lha", Size: 5}}}}
	look := func(seen, want, mark string, list int) {
		t.Helper()
		if got := a.lookAtStick(seen); got != want || a.games[0].Stick != mark || a.list != list {
			t.Errorf("%q, not %q; %q, not %q; list %d, not %d", got, want, a.games[0].Stick, mark, a.list, list)
		}
	}
	look("", stick, "yes", 1) // put in
	look(stick, stick, "yes", 1)
	os.Rename(stick, away)
	a.copy.Running = true
	look(stick, stick, "yes", 1) // not during a copy
	a.copy.Running = false
	look(stick, "", "", 2) // taken out
	os.Rename(away, stick)
	look("", stick, "yes", 3) // back
}

func TestTryFor(t *testing.T) {
	n := 0
	if err := tryFor(5*time.Second, func() error {
		if n++; n < 3 {
			return bad{inUse}
		}
		return nil
	}); err != nil || n != 3 {
		t.Error(err, n)
	}
}
