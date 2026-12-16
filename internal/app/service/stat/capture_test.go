package stat

import (
	"context"
	"testing"
	"time"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbuslocal"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func withRuntime(t *testing.T, look *Lookup, buf Buffer) {
	t.Helper()
	Set(&Runtime{Look: look, Buf: buf, Loc: time.UTC})
	t.Cleanup(func() { Set(nil) })
}

func TestOnBidSkipsAuctionTest(t *testing.T) {
	sink := &recSink{}
	mem := NewMemory(time.Minute)
	buf := NewBuffer(sink, 10, 10)
	withRuntime(t, &Lookup{Local: mem}, buf)
	ctx := trace.With(context.Background(), trace.New(0, uuid.Nil))
	OnBid(ctx, domain.Auction{ID: uuid.New(), Format: domain.FormatDisplay}, &openrtb2.BidRequest{
		ID:  "r1",
		Imp: []openrtb2.Imp{{ID: "i1"}},
	}, &openrtb2.BidResponse{SeatBid: []openrtb2.SeatBid{{Bid: []openrtb2.Bid{{ID: "b1", ImpID: "i1", CID: uuid.NewString()}}}}})
	if _, ok := mem.Get("b1"); ok {
		t.Fatal("test wrote snapshot")
	}
	buf.Flush()
	if len(sink.items) != 0 {
		t.Fatal("test wrote event")
	}
}

func TestOnBidSetsAdvertise(t *testing.T) {
	s := budget.Defaults()
	s.Advertise = "http://dsp:8"
	s.PublicHost = "dsp.example"
	budget.Set(budget.New(s, budget.NewMemory()))
	t.Cleanup(func() { budget.Set(nil) })
	mem := NewMemory(time.Minute)
	withRuntime(t, &Lookup{Local: mem}, NewBuffer(&recSink{}, 10, 10))
	OnBid(context.Background(), domain.Auction{ID: uuid.New(), Format: domain.FormatDisplay}, &openrtb2.BidRequest{
		ID:  "r1",
		Imp: []openrtb2.Imp{{ID: "i1"}},
	}, &openrtb2.BidResponse{SeatBid: []openrtb2.SeatBid{{Bid: []openrtb2.Bid{{ID: "b1", ImpID: "i1"}}}}})
	snap, ok := mem.Get("b1")
	if !ok || snap.Advertise != "http://dsp:8" {
		t.Fatalf("%+v ok %v", snap, ok)
	}
}

func TestOnBidPutsAndEmits(t *testing.T) {
	local := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() { _ = local.Close() })
	bus.Set(local)
	t.Cleanup(func() { bus.Set(nil) })
	sink := &recSink{}
	mem := NewMemory(time.Minute)
	buf := NewBuffer(sink, 10, 10)
	look := &Lookup{Local: mem}
	local.RegisterFanout(domain.EntityStat, Handler(look, buf))
	withRuntime(t, look, buf)
	camp := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	cr := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	OnBid(context.Background(), domain.Auction{ID: uuid.New(), Format: domain.FormatDisplay, Payment: domain.PaymentPerShow}, &openrtb2.BidRequest{
		ID:   "r1",
		Imp:  []openrtb2.Imp{{ID: "i1"}},
		User: &openrtb2.User{ID: "u-1"},
	}, &openrtb2.BidResponse{SeatBid: []openrtb2.SeatBid{{Bid: []openrtb2.Bid{{ID: "b1", ImpID: "i1", CID: camp.String(), CrID: cr.String(), Price: 2}}}}})
	snap, ok := mem.Get("b1")
	if !ok || snap.UserID != "u-1" || snap.CampaignID != camp || snap.EventAt.IsZero() || snap.EventAt.Location() != time.UTC {
		t.Fatalf("%+v ok %v", snap, ok)
	}
	buf.Flush()
	if len(sink.items) != 1 || sink.items[0].Kind != KindBid || sink.items[0].SpendMicros != 0 {
		t.Fatalf("%+v", sink.items)
	}
}

func TestOnBidSpendFollowsBidPrice(t *testing.T) {
	local := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() { _ = local.Close() })
	bus.Set(local)
	t.Cleanup(func() { bus.Set(nil) })
	mem := NewMemory(time.Minute)
	buf := NewBuffer(&recSink{}, 10, 10)
	look := &Lookup{Local: mem}
	local.RegisterFanout(domain.EntityStat, Handler(look, buf))
	withRuntime(t, look, buf)
	camp := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	cr := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	campaignstore.Replace(map[uint32]domain.Campaign{
		1: {BitID: 1, ID: camp, CPM: 0.1, Payment: domain.PaymentPerShow},
	})
	t.Cleanup(func() { campaignstore.Replace(nil) })

	send := func(id string, price float64) BidDto {
		t.Helper()
		OnBid(context.Background(), domain.Auction{ID: uuid.New(), Format: domain.FormatDisplay, Payment: domain.PaymentPerShow}, &openrtb2.BidRequest{
			ID:  id,
			Imp: []openrtb2.Imp{{ID: "i1"}},
		}, &openrtb2.BidResponse{SeatBid: []openrtb2.SeatBid{{Bid: []openrtb2.Bid{{ID: id, ImpID: "i1", CID: camp.String(), CrID: cr.String(), Price: price}}}}})
		snap, ok := mem.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		return snap
	}
	if got := send("tiny", 0.0004); got.SpendMicros != 0 {
		t.Fatalf("tiny %d", got.SpendMicros)
	}
	if got := send("zero", 0); got.SpendMicros != 0 {
		t.Fatalf("zero %d", got.SpendMicros)
	}
}

func TestOnBidStoresLandingOnlyWithMacro(t *testing.T) {
	mem := NewMemory(time.Minute)
	withRuntime(t, &Lookup{Local: mem}, NewBuffer(&recSink{}, 10, 10))
	camp := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	macroID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	plainID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	campaignstore.Replace(map[uint32]domain.Campaign{
		1: {
			BitID:   1,
			ID:      camp,
			Payment: domain.PaymentPerShow,
			Display: []domain.DisplayCreative{
				{Creative: domain.Creative{ID: macroID, TargetURL: "https://land.example/go?site={site_id}&c={cost}"}},
				{Creative: domain.Creative{ID: plainID, TargetURL: "https://land.example/plain"}},
			},
		},
	})
	t.Cleanup(func() { campaignstore.Replace(nil) })
	req := &openrtb2.BidRequest{
		ID:   "r1",
		Imp:  []openrtb2.Imp{{ID: "i1"}},
		Site: &openrtb2.Site{ID: "site 1"},
	}
	send := func(id string, creative uuid.UUID) BidDto {
		t.Helper()
		OnBid(context.Background(), domain.Auction{ID: uuid.New(), Format: domain.FormatDisplay, Payment: domain.PaymentPerShow}, req, &openrtb2.BidResponse{
			SeatBid: []openrtb2.SeatBid{{Bid: []openrtb2.Bid{{
				ID: id, ImpID: "i1", CID: camp.String(), CrID: creative.String(), Price: 3,
			}}}},
		})
		snap, ok := mem.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		return snap
	}
	if got := send("macro", macroID); got.Landing != "https://land.example/go?site=site%201&c=0.003" {
		t.Fatalf("landing %s", got.Landing)
	}
	if got := send("plain", plainID); got.Landing != "" {
		t.Fatalf("plain landing %s", got.Landing)
	}
}

func TestNoticeNurl(t *testing.T) {
	local := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() { _ = local.Close() })
	bus.Set(local)
	t.Cleanup(func() { bus.Set(nil) })
	sink := &recSink{}
	mem := NewMemory(time.Minute)
	mem.Put(sample(t))
	buf := NewBuffer(sink, 10, 10)
	look := &Lookup{Local: mem}
	local.RegisterFanout(domain.EntityStat, Handler(look, buf))
	Notice(KindNurl, budget.Key{ID: "r1"})
	buf.Flush()
	if len(sink.items) != 1 || sink.items[0].Kind != KindNurl {
		t.Fatalf("%+v", sink.items)
	}
}
