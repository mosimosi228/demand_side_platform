package stat

import (
	"context"
	"reflect"
	"sync"
	"testing"
	"time"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/bidrequest"
	"github.com/google/uuid"
	kitevent "github.com/mosimosi228/kit/eventbus"
	"github.com/mosimosi228/kit/eventbuslocal"
)

func sample(t *testing.T) Snapshot {
	t.Helper()
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	return Snapshot{
		BidID:         "r1",
		RequestID:     "r1",
		ImpID:         "i1",
		UserID:        "user-9",
		CampaignID:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		CreativeID:    uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		AuctionID:     uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		SourceID:      uuid.MustParse("44444444-4444-4444-4444-444444444444"),
		SiteID:        8,
		CountryID:     12,
		OSID:          3,
		DeviceLangID:  4,
		Format:        FormatInWeb,
		AuctionFormat: domain.FormatDisplay,
		Payment:       domain.PaymentPerShow,
		SpendMicros:   100,
		Day:           day,
	}
}

func TestSiteValueWebUsesDomain(t *testing.T) {
	got := bidrequest.SiteValue(false, "News.Example", "com.ignored")
	if got != "news.example" {
		t.Fatalf("got %q", got)
	}
}

func TestSiteValueAppUsesBundle(t *testing.T) {
	got := bidrequest.SiteValue(true, "news.example", "com.Publisher.App")
	if got != "com.Publisher.App" {
		t.Fatalf("got %q", got)
	}
}

func TestSiteValueEmpty(t *testing.T) {
	if bidrequest.SiteValue(false, "  ", "") != "" {
		t.Fatal("web empty")
	}
	if bidrequest.SiteValue(true, "x.com", " ") != "" {
		t.Fatal("app empty")
	}
}

func TestSnapshotPutGet(t *testing.T) {
	s := sample(t)
	mem := NewMemory(time.Minute)
	mem.Put(s)
	got, ok := mem.Get("r1")
	if !ok || got.CampaignID != s.CampaignID {
		t.Fatalf("got %+v ok %v", got, ok)
	}
}

func TestSnapshotMiss(t *testing.T) {
	mem := NewMemory(time.Minute)
	if _, ok := mem.Get("r1"); ok {
		t.Fatal("miss")
	}
}

func TestPeerOnMissThenLocal(t *testing.T) {
	s := sample(t)
	remote := NewMemory(time.Minute)
	remote.Put(s)
	look := &Lookup{Local: NewMemory(time.Minute), Peer: remote}
	got, ok := look.Get("r1")
	if !ok || got.UserID != "user-9" {
		t.Fatal("peer")
	}
	if _, ok := look.Local.Get("r1"); !ok {
		t.Fatal("not cached")
	}
}

func TestSnapshotTTLExpire(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	mem := NewMemory(time.Second)
	mem.now = func() time.Time { return now }
	mem.Put(sample(t))
	now = now.Add(2 * time.Second)
	if _, ok := mem.Get("r1"); ok {
		t.Fatal("expired")
	}
}

func TestBidNurlSpendZero(t *testing.T) {
	s := sample(t)
	if Build(s, KindBid).SpendMicros != 0 {
		t.Fatal("bid")
	}
	if Build(s, KindNurl).SpendMicros != 0 {
		t.Fatal("nurl")
	}
}

func TestShowSpendOnlyPerShow(t *testing.T) {
	s := sample(t)
	s.Payment = domain.PaymentPerShow
	if Build(s, KindShow).SpendMicros != 100 {
		t.Fatal("show cpm")
	}
	s.Payment = domain.PaymentPerClick
	if Build(s, KindShow).SpendMicros != 0 {
		t.Fatal("show cpc")
	}
}

func TestClickSpendOnlyPerClick(t *testing.T) {
	s := sample(t)
	s.Payment = domain.PaymentPerClick
	if Build(s, KindClick).SpendMicros != 100 {
		t.Fatal("click cpc")
	}
	s.Payment = domain.PaymentPerShow
	if Build(s, KindClick).SpendMicros != 0 {
		t.Fatal("click cpm")
	}
}

func TestEventIDsNotStrings(t *testing.T) {
	e := Build(sample(t), KindBid)
	if e.CountryID != 12 || e.OSID != 3 {
		t.Fatalf("ids %+v", e)
	}
	rt := reflect.TypeOf(e.Snapshot)
	for _, name := range []string{"Country", "OS", "DeviceLang"} {
		if _, ok := rt.FieldByName(name); ok {
			t.Fatalf("string field %s", name)
		}
	}
}

func TestEventCopiesUserID(t *testing.T) {
	if Build(sample(t), KindShow).UserID != "user-9" {
		t.Fatal("user")
	}
}

func TestDailyKeyOmitsUserAndKind(t *testing.T) {
	e := Build(sample(t), KindClick)
	k := DailyOf(e)
	rt := reflect.TypeOf(k)
	if _, ok := rt.FieldByName("UserID"); ok {
		t.Fatal("user_id in daily")
	}
	if _, ok := rt.FieldByName("Kind"); ok {
		t.Fatal("kind in daily")
	}
	if k.CampaignID != e.CampaignID || k.CountryID != e.CountryID {
		t.Fatal("ids")
	}
}

type recSink struct {
	mu    sync.Mutex
	items []Event
}

func (r *recSink) Insert(batch []Event) {
	r.mu.Lock()
	r.items = append(r.items, batch...)
	r.mu.Unlock()
}

func TestBufferAccepts(t *testing.T) {
	sink := &recSink{}
	buf := NewBuffer(sink, 10, 10)
	buf.Add(Build(sample(t), KindBid))
	buf.Flush()
	if len(sink.items) != 1 {
		t.Fatalf("got %d", len(sink.items))
	}
}

func TestBufferDropWhenFull(t *testing.T) {
	sink := &recSink{}
	buf := NewBuffer(sink, 1, 1)
	buf.Add(Build(sample(t), KindBid))
	buf.Add(Build(sample(t), KindNurl))
	buf.Flush()
	if len(sink.items) != 1 {
		t.Fatalf("dropped want 1 got %d", len(sink.items))
	}
}

func TestBufferFlushBatch(t *testing.T) {
	sink := &recSink{}
	buf := NewBuffer(sink, 10, 10)
	buf.Add(Build(sample(t), KindBid))
	buf.Add(Build(sample(t), KindShow))
	buf.Flush()
	if len(sink.items) != 2 {
		t.Fatalf("batch %d", len(sink.items))
	}
}

func TestIngestMissEmptySink(t *testing.T) {
	sink := &recSink{}
	buf := NewBuffer(sink, 10, 10)
	look := &Lookup{Local: NewMemory(time.Minute)}
	Ingest(context.Background(), look, buf, KindBid, "r1")
	buf.Flush()
	if len(sink.items) != 0 {
		t.Fatal("miss wrote")
	}
}

func TestIngestHitWritesOne(t *testing.T) {
	sink := &recSink{}
	buf := NewBuffer(sink, 10, 10)
	mem := NewMemory(time.Minute)
	mem.Put(sample(t))
	Ingest(context.Background(), &Lookup{Local: mem}, buf, KindShow, "r1")
	buf.Flush()
	if len(sink.items) != 1 || sink.items[0].Kind != KindShow {
		t.Fatalf("%+v", sink.items)
	}
}

func TestIngestSkipsAuctionTest(t *testing.T) {
	sink := &recSink{}
	buf := NewBuffer(sink, 10, 10)
	mem := NewMemory(time.Minute)
	mem.Put(sample(t))
	ctx := trace.With(context.Background(), trace.New(0, uuid.Nil))
	Ingest(ctx, &Lookup{Local: mem}, buf, KindBid, "r1")
	buf.Flush()
	if len(sink.items) != 0 {
		t.Fatal("test wrote")
	}
}

func TestAllowOwnerOnly(t *testing.T) {
	mine := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	other := uuid.MustParse("99999999-9999-9999-9999-999999999999")
	got := Allow(false, nil, []uuid.UUID{mine, other})
	if len(got) != 2 {
		t.Fatalf("owned list is the already-filtered set, got %v", got)
	}
	got = Allow(false, []uuid.UUID{other}, []uuid.UUID{mine})
	if len(got) != 0 {
		t.Fatal("foreign")
	}
}

func TestAllowSeeAll(t *testing.T) {
	a := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	b := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	got := Allow(true, nil, []uuid.UUID{a, b})
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
}

func TestAllowForeignCampaignEmpty(t *testing.T) {
	mine := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	other := uuid.MustParse("99999999-9999-9999-9999-999999999999")
	if got := Allow(false, []uuid.UUID{other}, []uuid.UUID{mine}); len(got) != 0 {
		t.Fatal("foreign")
	}
	if got := Allow(true, []uuid.UUID{other}, []uuid.UUID{mine}); len(got) != 0 {
		t.Fatal("see_all still needs id in list")
	}
	if got := Allow(true, []uuid.UUID{other}, []uuid.UUID{mine, other}); len(got) != 1 || got[0] != other {
		t.Fatal("filter")
	}
}

func TestAllowIntersect(t *testing.T) {
	a := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	b := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	c := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	got := Allow(true, []uuid.UUID{a, c, a}, []uuid.UUID{a, b})
	if len(got) != 1 || got[0] != a {
		t.Fatalf("%v", got)
	}
}

func TestFormatInWebInApp(t *testing.T) {
	if FormatOf(false) != FormatInWeb || FormatOf(true) != FormatInApp {
		t.Fatal("format")
	}
}

func TestNormalizeGroup(t *testing.T) {
	got, ok := NormalizeGroup("")
	if !ok || got != "date" {
		t.Fatal(got)
	}
	if _, ok := NormalizeGroup("user_id"); ok {
		t.Fatal("user_id")
	}
	if got, ok := NormalizeGroup("format"); !ok || got != "format" {
		t.Fatal(got)
	}
}

func TestNopReaderEmpty(t *testing.T) {
	rows := (NopReader{}).Aggregate(Query{}, nil)
	if rows == nil || len(rows) != 0 {
		t.Fatalf("%v", rows)
	}
}

func TestFanoutStatLocalNotViaInterfaceNATS(t *testing.T) {
	local := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() { _ = local.Close() })
	bus.Set(local)
	t.Cleanup(func() { bus.Set(nil) })
	var got kitevent.Message
	local.RegisterFanout(domain.EntityStat, func(msg kitevent.Message) { got = msg })
	Emit(KindBid, "r1")
	if got.Entity != domain.EntityStat || got.EntityID != "r1" {
		t.Fatalf("%+v", got)
	}
	if got.Meta["event"] != string(KindBid) {
		t.Fatalf("meta %+v", got.Meta)
	}
}
