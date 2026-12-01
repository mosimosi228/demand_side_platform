package bid

import (
	"testing"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

func TestSeatLists(t *testing.T) {
	owner := uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	upper := "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE"
	campaigns := []domain.Campaign{{BitID: 1, OwnerID: owner}, {BitID: 2, OwnerID: uuid.Nil}}

	kept, dropped := splitWSeat(campaigns, nil)
	if len(dropped) != 0 || len(kept) != 2 {
		t.Fatalf("empty wseat kept %d dropped %d", len(kept), len(dropped))
	}

	kept, dropped = splitWSeat(campaigns, []string{owner.String()})
	if len(kept) != 1 || kept[0].BitID != 1 || len(dropped) != 1 {
		t.Fatalf("wseat hit kept %#v dropped %#v", kept, dropped)
	}

	kept, dropped = splitWSeat(campaigns, []string{upper})
	if len(kept) != 0 || len(dropped) != 2 {
		t.Fatalf("uppercase wseat kept %d", len(kept))
	}

	kept, dropped = splitBSeat(campaigns, []string{owner.String()})
	if len(dropped) != 1 || dropped[0].BitID != 1 || len(kept) != 1 {
		t.Fatalf("bseat kept %#v dropped %#v", kept, dropped)
	}

	kept, _ = splitWSeat(campaigns, []string{owner.String()})
	kept, dropped = splitBSeat(kept, []string{owner.String()})
	if len(kept) != 0 || len(dropped) != 1 || dropped[0].BitID != 1 {
		t.Fatalf("both lists kept %#v dropped %#v", kept, dropped)
	}

	kept, dropped = splitWSeat([]domain.Campaign{{BitID: 3, OwnerID: owner}}, []string{"other-seat"})
	if len(kept) != 0 || len(dropped) != 1 {
		t.Fatalf("wseat miss kept %d", len(kept))
	}
}
