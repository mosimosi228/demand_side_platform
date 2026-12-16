package campaignprice

import (
	"errors"
	"testing"

	"ad-network/demand/internal/domain"
)

func TestPrepareKeepsSiteAndPair(t *testing.T) {
	rows, err := Prepare([]Row{
		{SiteID: " site-1 ", SpotID: " ", Price: 10},
		{SiteID: "site-1", SpotID: " spot-1 ", Price: 20},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].SiteID != "site-1" || rows[0].SpotID != "" || rows[0].Price != 10 {
		t.Fatalf("site row %#v", rows)
	}
	if rows[1].SpotID != "spot-1" || rows[1].Price != 20 {
		t.Fatalf("pair %#v", rows[1])
	}
}

func TestPrepareRejectsEmptySiteZeroAndDuplicate(t *testing.T) {
	if _, err := Prepare([]Row{{SiteID: "  ", Price: 1}}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("site %v", err)
	}
	if _, err := Prepare([]Row{{SiteID: "s", Price: 0}}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("zero %v", err)
	}
	if _, err := Prepare([]Row{{SiteID: "s", Price: 0.0005}}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("below min %v", err)
	}
	if _, err := Prepare([]Row{
		{SiteID: "s", SpotID: "z", Price: 1},
		{SiteID: " s ", SpotID: " z ", Price: 2},
	}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("dup %v", err)
	}
}
