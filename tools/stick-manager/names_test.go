package main

import (
	"slices"
	"testing"
)

func TestTags(t *testing.T) {
	for _, c := range []struct {
		file, dir string
		marks     []string
		langs     []string
		kick      string
		year      int
		maker     string
		key       string
	}{
		{"Anstoss (1993)(Ascon)(AGA)(De)", "", []string{"aga"}, []string{"de"}, "", 1993, "Ascon", "anstoss"},
		{"Skeleton Krew (1995)(Core Design)(AGA)[cr PSG][a]", "", []string{"cracked", "alt", "aga"}, []string{"en"}, "", 1995, "Core Design", "skeletonkrew"},
		{"Bard's Tale II, The (1988)(Electronic Arts)[cr][m](Character)", "", []string{"cracked", "hacked"}, []string{"en"}, "", 1988, "Electronic Arts", "bardstale2"},
		{"Battle Isle (19xx)(Blue Byte)[cr Death Angel][data disk]", "", []string{"cracked", "extra"}, []string{"en"}, "", 0, "Blue Byte", "battleisle"},
		{"7 Colors (1991)(Infogrames)(M5)", "", nil, []string{"multi"}, "", 1991, "Infogrames", "7colors"},
		{"Academy (1987)(CRL)[KS1.2]", "", nil, []string{"en"}, "1.2", 1987, "CRL", "academy"},
		{"Sim Ant v1.2 (demo-playable) (1991)(Maxis)(US)(NTSC)[b][v SCA]", "", []string{"demo", "bad", "ntsc"}, []string{"en"}, "", 1991, "Maxis", "simant"},
		{"Game (1994)(ICE)(DE)[f AGA]", "", []string{"fixed"}, []string{"de"}, "", 1994, "ICE", "game"},
		{"Game (1994)(-)(PAL-NTSC)(de-fr)", "x (AGA)", []string{"aga"}, []string{"de", "fr"}, "", 1994, "", "game"},
	} {
		g, _ := adfTags(c.file, c.dir)
		if !slices.Equal(g.Marks, c.marks) || !slices.Equal(g.Langs, c.langs) || g.Kick != c.kick || g.Year != c.year || g.Maker != c.maker || titleKey(adfName(c.file)) != c.key {
			t.Errorf("%s: %+v key %s", c.file, g, titleKey(adfName(c.file)))
		}
	}
	for f, want := range map[string]Tags{
		"AlienBreed2_v1.2_AGA_0123":     {Marks: []string{"aga"}, Langs: []string{"en"}, Version: "1.2"},
		"Ogre_v1.0_NTSC_1386":           {Marks: []string{"ntsc"}, Langs: []string{"en"}, Version: "1.0"},
		"Simon_v1.0_CD32_De":            {Marks: []string{"cd32"}, Langs: []string{"de"}, Version: "1.0"},
		"SkidMarks_v2.0_EnFrDe":         {Langs: []string{"en", "fr", "de"}, Version: "2.0"},
		"Gods_v1.0_NoIntro_512k_Ocean":  {Langs: []string{"en"}, Version: "1.0"},
		"AfterTheWar_v1.0_NONAGA_Files": {Langs: []string{"en"}, Version: "1.0"},
	} {
		if g := whdTags(f); !slices.Equal(g.Marks, want.Marks) || !slices.Equal(g.Langs, want.Langs) || g.Version != want.Version {
			t.Errorf("%s: %+v", f, g)
		}
	}
	for _, p := range [][2]string{{"Addams Family, The v1.1", "The Addams Family AGA"}, {"Turrican II - The Final Fight", "Turrican 2 The Final Fight"}} {
		if titleKey(p[0]) != titleKey(p[1]) {
			t.Error(p, titleKey(p[0]), titleKey(p[1]))
		}
	}
}
