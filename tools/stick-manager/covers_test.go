package main

import (
	"slices"
	"strings"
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
