package bid

import (
	"strings"
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestWrapResponseNURL(t *testing.T) {
	s := budget.Defaults()
	s.Advertise = "http://dsp:8"
	b := budget.New(s, budget.NewMemory())
	budget.Set(b)
	t.Cleanup(func() { budget.Set(nil) })
	resp := wrapResponse(&openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}, domain.Campaign{ID: uuid.New()}, domain.Creative{ID: uuid.New()}, openrtb2.Bid{})
	got := resp.SeatBid[0].Bid[0]
	if !strings.Contains(got.NURL, "/budget/win") || !strings.Contains(got.LURL, "/budget/loss") {
		t.Fatalf("nurl %s lurl %s", got.NURL, got.LURL)
	}
}

func TestWrapResponseEmptyID(t *testing.T) {
	resp := wrapResponse(&openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "i"}}}, domain.Campaign{}, domain.Creative{}, openrtb2.Bid{})
	got := resp.SeatBid[0].Bid[0]
	if got.NURL != "" || got.LURL != "" {
		t.Fatalf("empty id %s %s", got.NURL, got.LURL)
	}
}
