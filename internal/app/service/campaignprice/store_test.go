package campaignprice

import "testing"

func TestLookupPairBeatsSite(t *testing.T) {
	Replace(map[uint32]map[string]map[string]float64{
		1: {
			"site-1": {"spot-9": 20, "": 10},
			"Site-1": {"": 7},
		},
	})
	t.Cleanup(func() { Replace(nil) })

	if price, ok := Lookup(1, "site-1", "spot-9"); !ok || price != 20 {
		t.Fatalf("pair %v %v", price, ok)
	}
	if price, ok := Lookup(1, "site-1", "other"); !ok || price != 10 {
		t.Fatalf("site %v %v", price, ok)
	}
	if price, ok := Lookup(1, "site-1", ""); !ok || price != 10 {
		t.Fatalf("empty spot %v %v", price, ok)
	}
	if _, ok := Lookup(1, "missing", "spot-9"); ok {
		t.Fatal("unknown site")
	}
	if _, ok := Lookup(1, "", "spot-9"); ok {
		t.Fatal("empty site")
	}
	if price, ok := Lookup(1, "Site-1", "spot-9"); !ok || price != 7 {
		t.Fatalf("case %v %v", price, ok)
	}
}

func TestReplaceDropsRemovedPrice(t *testing.T) {
	Replace(map[uint32]map[string]map[string]float64{
		4: {"site-1": {"spot-9": 20, "": 10}},
	})
	Replace(map[uint32]map[string]map[string]float64{
		4: {"site-1": {"": 10}},
	})
	t.Cleanup(func() { Replace(nil) })
	if price, ok := Lookup(4, "site-1", "spot-9"); !ok || price != 10 {
		t.Fatalf("removed pair %v %v", price, ok)
	}
}
