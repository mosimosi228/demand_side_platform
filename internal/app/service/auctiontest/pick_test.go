package auctiontest

import "testing"

func TestPickStringSpecifiedAndRandom(t *testing.T) {
	got, origin := pickString("keep-me", []string{"a", "b"})
	if got != "keep-me" || origin != originSpecified {
		t.Fatalf("specified: %s %s", got, origin)
	}
	got, origin = pickString("", []string{"only"})
	if got != "only" || origin != originRandom {
		t.Fatalf("random: %s %s", got, origin)
	}
	got, origin = pickString("", nil)
	if got != "" || origin != originEmpty {
		t.Fatalf("empty: %s %s", got, origin)
	}
}

func TestPickCategoriesSkipsAdultUnlessSpecified(t *testing.T) {
	cats, origin := pickCategories([]string{"IAB25-3"}, false)
	if len(cats) != 1 || cats[0] != "IAB25-3" || origin != originSpecified {
		t.Fatalf("specified adult: %#v %s", cats, origin)
	}
	for i := 0; i < 20; i++ {
		cats, origin = pickCategories(nil, false)
		if origin != originRandom || len(cats) != 1 {
			t.Fatalf("random: %#v %s", cats, origin)
		}
		if cats[0] == "IAB25-3" {
			t.Fatal("random pool included adult on a mainstream auction")
		}
	}
}
