package handler

import (
	"testing"

	"ad-network/demand/internal/app/service/stat"
	"github.com/google/uuid"
)

func TestPageOf(t *testing.T) {
	rows := []stat.Row{{GroupKey: "a"}, {GroupKey: "b"}, {GroupKey: "c"}}
	got, total := pageOf(rows, 2, 2)
	if total != 3 || len(got) != 1 || got[0].GroupKey != "c" {
		t.Fatalf("%v %d", got, total)
	}
	got, total = pageOf(rows, 0, 0)
	if total != 3 || len(got) != 3 {
		t.Fatalf("defaults %v %d", got, total)
	}
	got, _ = pageOf(rows, 9, 25)
	if len(got) != 0 {
		t.Fatal(got)
	}
}

func TestCSVUUIDs(t *testing.T) {
	a := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	b := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	got, err := csvUUIDs(a.String() + "," + b.String())
	if err != nil || len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := csvUUIDs("nope"); err == nil {
		t.Fatal("want err")
	}
}

func TestCSVPick(t *testing.T) {
	got := csvPick("in_web,nope,in_app,in_web", map[string]struct{}{"in_web": {}, "in_app": {}})
	if len(got) != 2 || got[0] != "in_web" || got[1] != "in_app" {
		t.Fatalf("%v", got)
	}
}
