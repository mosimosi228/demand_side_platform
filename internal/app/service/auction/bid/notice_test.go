package bid

import (
	"strings"
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func withPublicBook(t *testing.T) {
	t.Helper()
	s := budget.Defaults()
	s.PublicHost = "dsp.example"
	s.Advertise = "http://dsp:8"
	budget.Set(budget.New(s, budget.NewMemory()))
	t.Cleanup(func() { budget.Set(nil) })
}

func TestWrapResponseNURL(t *testing.T) {
	withPublicBook(t)
	owner := uuid.New()
	bidID := uuid.NewString()
	cr := uuid.New()
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	n := budget.NoticesOf(req, budget.Key{ID: bidID}, cr)
	resp := wrapResponse(req, domain.Campaign{ID: uuid.New(), OwnerID: owner}, bidID, n, openrtb2.Bid{})
	got := resp.SeatBid[0]
	if got.Seat != owner.String() {
		t.Fatalf("seat %s", got.Seat)
	}
	b := got.Bid[0]
	if b.ID != bidID {
		t.Fatalf("id %s", b.ID)
	}
	if !strings.HasPrefix(b.NURL, "https://dsp.example/budget/win?") || !strings.Contains(b.NURL, "id="+bidID) || strings.Contains(b.NURL, "imp=") {
		t.Fatalf("nurl %s", b.NURL)
	}
	if !strings.Contains(b.LURL, "/budget/loss") {
		t.Fatalf("lurl %s", b.LURL)
	}
}

func TestWrapResponseEmptyID(t *testing.T) {
	resp := wrapResponse(&openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "i"}}}, domain.Campaign{}, "", budget.Notices{}, openrtb2.Bid{})
	got := resp.SeatBid[0].Bid[0]
	if got.NURL != "" || got.LURL != "" {
		t.Fatalf("empty id %s %s", got.NURL, got.LURL)
	}
}

func TestWrapResponseHTTPWhenInsecure(t *testing.T) {
	withPublicBook(t)
	zero := int8(0)
	bidID := uuid.NewString()
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i", Secure: &zero}}}
	n := budget.NoticesOf(req, budget.Key{ID: bidID}, uuid.New())
	resp := wrapResponse(req, domain.Campaign{OwnerID: uuid.New()}, bidID, n, openrtb2.Bid{})
	if !strings.HasPrefix(resp.SeatBid[0].Bid[0].NURL, "http://dsp.example/budget/win?") {
		t.Fatalf("nurl %s", resp.SeatBid[0].Bid[0].NURL)
	}
}

func TestWrapResponsePreviewOmitsNotices(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := wrapResponse(req, domain.Campaign{OwnerID: uuid.New()}, uuid.NewString(), budget.Notices{}, openrtb2.Bid{})
	got := resp.SeatBid[0].Bid[0]
	if got.NURL != "" || got.LURL != "" {
		t.Fatalf("preview %s %s", got.NURL, got.LURL)
	}
}
