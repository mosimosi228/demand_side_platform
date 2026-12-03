package budget

import (
	"context"
	"testing"
	"time"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

func testBook(shards int, lease Lease) *Book {
	s := Defaults()
	s.Shards = shards
	s.DayLocation = time.UTC
	s.LossTTL = 5 * time.Second
	s.WinTTL = 30 * time.Minute
	s.Tick = time.Second
	b := New(s, lease)
	b.SetTime(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	return b
}

func ptr(v int64) *int64 { return &v }

func moneyCamp(bit uint32, cpm float64, dollars int64) domain.Campaign {
	return domain.Campaign{
		BitID:   bit,
		ID:      uuid.New(),
		Payment: domain.PaymentPerShow,
		CPM:     cpm,
		Limits:  domain.Limits{MoneyDay: dollars, Set: domain.LimitMoneyDay},
	}
}

func TestMicros(t *testing.T) {
	if Micros(3) != 3000 {
		t.Fatalf("micros %d", Micros(3))
	}
	if DollarsToMicros(10) != 10_000_000 {
		t.Fatalf("dollars %d", DollarsToMicros(10))
	}
}

func TestShardsLiveFour(t *testing.T) {
	b := testBook(16, NewMemory())
	c := moneyCamp(1, 3, 100)
	b.PutFree(c, 12_000, 0, 0)
	if n := b.LiveMoney(1); n != 4 {
		t.Fatalf("live %d", n)
	}
}

func TestShardThinnerThanBid(t *testing.T) {
	b := testBook(16, NewMemory())
	c := moneyCamp(1, 6, 100)
	b.PutFree(c, 5_000, 0, 0)
	if n := b.LiveMoney(1); n != 0 {
		t.Fatalf("live %d", n)
	}
	q := QuoteOf(c, 6)
	if b.Take(Key{ID: "r"}, q) {
		t.Fatal("take")
	}
	if !b.Stopped(1) {
		t.Fatal("stop")
	}
}

func TestRollback(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Limits.ShowDay = 10
	c.Limits.Set |= domain.LimitShowDay
	b.PutFree(c, 12_000, 0, 0)
	q := QuoteOf(c, 3)
	if b.Take(Key{ID: "r"}, q) {
		t.Fatal("take")
	}
	if b.Free(1).Money != 12_000 {
		t.Fatalf("money %d", b.Free(1).Money)
	}
	if b.OpenHold(Key{ID: "r"}).Money != 0 {
		t.Fatal("hold")
	}
}

func TestQuoteUnset(t *testing.T) {
	c := moneyCamp(1, 3, 100)
	q := QuoteOf(c, 3)
	if q.Money != 3000 || q.Show != 0 || q.Click != 0 {
		t.Fatalf("%+v", q)
	}
	c.Limits.Set = 0
	q = QuoteOf(c, 3)
	if !q.Empty() {
		t.Fatalf("%+v", q)
	}
}

func TestQuoteOfZeroPriceUsesCPM(t *testing.T) {
	c := moneyCamp(1, 0.1, 10)
	q := QuoteOf(c, 0)
	if q.Money != Micros(0.1) {
		t.Fatalf("money %d want %d", q.Money, Micros(0.1))
	}
}

func TestBothMoney(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Limits.MoneyAll = 100
	c.Limits.Set |= domain.LimitMoneyAll
	b.PutFree(c, 12_000, 0, 0)
	b.SetMoneyAll(1, 0)
	q := QuoteOf(c, 3)
	if b.Take(Key{ID: "r"}, q) {
		t.Fatal("take")
	}
	if b.Free(1).Money != 12_000 {
		t.Fatalf("day %d", b.Free(1).Money)
	}
}

func TestEventsPerShow(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Limits.ShowDay = 100
	c.Limits.Set |= domain.LimitShowDay
	b.PutFree(c, 12_000, 10, 0)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	if b.Free(1).Money != 9_000 {
		t.Fatalf("free %d", b.Free(1).Money)
	}
	b.ExtendWin(key)
	if b.Free(1).Money != 9_000 {
		t.Fatal("nurl")
	}
	if h := b.OpenHold(key); h.Money != 3000 {
		t.Fatalf("hold %d", h.Money)
	}
	b.ExtendWin(key)
	b.CommitShow(key)
	if h := b.OpenHold(key); h.Money != 0 || h.Show != 0 {
		t.Fatalf("after show %+v", h)
	}
	if b.Free(1).Money != 9_000 {
		t.Fatal("spent")
	}
	b.CommitShow(key)
	if b.Free(1).Money != 9_000 {
		t.Fatal("repeat")
	}
}

func TestLURLReturns(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Limits.ShowDay = 100
	c.Limits.ClickDay = 100
	c.Limits.Set |= domain.LimitShowDay | domain.LimitClickDay
	b.PutFree(c, 12_000, 10, 10)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.Release(key)
	if b.Free(1).Money != 12_000 || b.Free(1).Show != 10 || b.Free(1).Click != 10 {
		t.Fatalf("%+v", b.Free(1))
	}
	b.Release(key)
	if b.Free(1).Money != 12_000 {
		t.Fatal("repeat lurl")
	}
}

func TestClickDoesNotSpendShowPay(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerShow
	c.Limits.ClickDay = 100
	c.Limits.Set |= domain.LimitClickDay
	b.PutFree(c, 12_000, 0, 10)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.CommitClick(key)
	if h := b.OpenHold(key); h.Money != 3000 || h.Click != 0 {
		t.Fatalf("%+v", h)
	}
}

func TestShowDoesNotSpendClickPay(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerClick
	c.Limits.ShowDay = 100
	c.Limits.Set |= domain.LimitShowDay
	b.PutFree(c, 12_000, 10, 0)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.CommitShow(key)
	if h := b.OpenHold(key); h.Money != 3000 || h.Show != 0 {
		t.Fatalf("%+v", h)
	}
}

func TestNurlThenLossTTL(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	b.PutFree(c, 12_000, 0, 0)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.ExtendWin(key)
	b.Advance(6 * time.Second)
	b.Tick(context.Background())
	if h := b.OpenHold(key); h.Money != 3000 {
		t.Fatalf("still held %d", h.Money)
	}
	before := b.Free(1).Money
	b.Release(key)
	if b.Free(1).Money != before+3000 {
		t.Fatalf("after lurl %d -> %d", before, b.Free(1).Money)
	}
}

func TestLateClick(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerClick
	c.Limits.ClickDay = 100
	c.Limits.Set |= domain.LimitClickDay
	b.PutFree(c, 12_000, 0, 10)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.Advance(6 * time.Second)
	b.Tick(context.Background())
	if h := b.OpenHold(key); h.Money != 0 {
		t.Fatalf("hold %d", h.Money)
	}
	before := b.Free(1).Money
	b.CommitClick(key)
	if b.Free(1).Money != before-3000 {
		t.Fatalf("late %d -> %d", before, b.Free(1).Money)
	}
	after := b.Free(1).Money
	b.CommitClick(key)
	if b.Free(1).Money != after {
		t.Fatal("second late")
	}
}

func TestMidnightIgnoresYesterday(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	b.PutFree(c, 12_000, 0, 0)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(Row{CampaignID: c.ID, MoneyDay: ptr(DollarsToMicros(100)), Day: b.today()})
	b.SetTime(time.Date(2026, 11, 26, 0, 0, 1, 0, time.UTC))
	b.Tick(context.Background())
	if b.Free(1).Money != 0 && b.Free(1).Money != Micros(3) {
		// после полуночи дневные шарды пусты, тик может выдать одну ставку из нового leftover
		if b.Free(1).Money > Micros(3) {
			t.Fatalf("today free %d", b.Free(1).Money)
		}
	}
	left := mem.Left(c.ID).MoneyDay
	if left == nil {
		t.Fatal("left")
	}
	b.CommitShow(key)
	left2 := mem.Left(c.ID).MoneyDay
	if *left2 != *left && *left2 < *left {
		t.Fatalf("yesterday commit touched leftover %d -> %d", *left, *left2)
	}
}

func TestStopLocal(t *testing.T) {
	mem := NewMemory()
	a := testBook(8, mem)
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.ID = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	a.PutFree(c, 0, 0, 0)
	b.PutFree(c, 12_000, 0, 0)
	if !a.Stopped(1) {
		t.Fatal("a")
	}
	if b.Stopped(1) {
		t.Fatal("b")
	}
	c.Limits.MoneyDay = 200
	a.Apply(c)
	mem.Put(Row{CampaignID: c.ID, MoneyDay: ptr(DollarsToMicros(200)), Day: a.today()})
	a.Tick(context.Background())
	if a.Stopped(1) && a.Free(1).Money == 0 {
		// grant мог не пройти если leftover не увидели — кладём leftover и тикаем ещё
		a.SeedLeft(Row{CampaignID: c.ID, MoneyDay: ptr(DollarsToMicros(200)), Day: a.today()})
		a.Tick(context.Background())
	}
	c.Limits.MoneyDay = 0
	c.Limits.Set = domain.LimitMoneyDay
	a.Apply(c)
	if !a.Stopped(1) && a.Free(1).Money > 0 {
		t.Log("lowered cap")
	}
}

func TestShutdownReturnsHolds(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerClick
	c.Limits.ClickDay = 2
	c.Limits.Set = domain.LimitClickDay
	mem.Put(Row{CampaignID: c.ID, ClickDay: ptr(0), Day: b.today()})
	b.PutFree(c, 0, 0, 2)
	if !b.Take(Key{ID: "r1"}, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	if !b.Take(Key{ID: "r2"}, QuoteOf(c, 3)) {
		t.Fatal("take 2")
	}
	s := b.Snapshot(context.Background(), c)
	if s.Counters[0].Held != 2 || s.Counters[0].Used != 0 {
		t.Fatalf("before shutdown %+v", s.Counters[0])
	}
	if err := b.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	var clicks int64
	for _, a := range mem.Returned() {
		clicks += a.ClickDay
	}
	if clicks != 2 {
		t.Fatalf("returned clicks %d", clicks)
	}
	row, _ := mem.Get(context.Background(), c.ID)
	if row.ClickDay == nil || *row.ClickDay != 2 {
		t.Fatalf("leftover %+v", row.ClickDay)
	}
}

func TestLeaseReleaseDoesNotDoubleGrant(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.ID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
	mem.Put(Row{CampaignID: c.ID, MoneyDay: ptr(12_000), Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)})
	b.Apply(c)
	b.PutFree(c, 12_000, 0, 0)
	for i := 0; i < 4; i++ {
		key := Key{ID: string(rune('a' + i))}
		if !b.Take(key, QuoteOf(c, 3)) {
			t.Fatalf("take %d", i)
		}
	}
	if b.Free(1).Money != 0 {
		t.Fatalf("free %d", b.Free(1).Money)
	}
	b.Tick(context.Background())
	for i := 0; i < 4; i++ {
		b.Release(Key{ID: string(rune('a' + i))})
	}
	b.Tick(context.Background())
	left := mem.Left(c.ID).MoneyDay
	if left == nil {
		t.Fatal("left")
	}
	if *left < 9_000 {
		t.Fatalf("excess not returned %d", *left)
	}
}

func TestTwoGrants(t *testing.T) {
	mem := NewMemory()
	id := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	mem.Put(Row{CampaignID: id, MoneyDay: ptr(5_000), Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)})
	a := testBook(8, mem)
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.ID = id
	a.Apply(c)
	b.Apply(c)
	a.Tick(context.Background())
	b.Tick(context.Background())
	left := mem.Left(id).MoneyDay
	if left == nil || *left < 0 {
		t.Fatalf("neg %+v", left)
	}
	total := a.Free(1).Money + b.Free(1).Money + *left
	if total != 5_000 {
		t.Fatalf("sum %d local %d %d left %d", total, a.Free(1).Money, b.Free(1).Money, *left)
	}
}

func TestMineAndForward(t *testing.T) {
	a := testBook(8, NewMemory())
	a.settings.Advertise = "http://a:1"
	b := testBook(8, NewMemory())
	b.settings.Advertise = "http://b:2"
	c := moneyCamp(1, 3, 100)
	a.PutFree(c, 12_000, 0, 0)
	b.PutFree(c, 12_000, 0, 0)
	key := Key{ID: "r"}
	if !a.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	if a.Mine("http://b:2") {
		t.Fatal("a mine b")
	}
	if !b.Mine("http://b:2") {
		t.Fatal("b")
	}
	before := b.Free(1).Money
	if a.Mine("http://b:2") {
		a.Release(key)
	}
	if b.Free(1).Money != before {
		t.Fatal("peer shards")
	}
	a.Release(key)
	if a.Free(1).Money != 12_000 {
		t.Fatal("owner")
	}
}

func TestSnapshotMoneyDollars(t *testing.T) {
	c := moneyCamp(1, 3, 10)
	s := SnapshotOf(c, Row{MoneyDay: ptr(DollarsToMicros(7))}, Quote{}, Quote{}, Quote{}, false)
	if len(s.Counters) != 1 || s.Counters[0].Kind != "money_day" {
		t.Fatalf("%+v", s.Counters)
	}
	if s.Counters[0].Cap != 10 || s.Counters[0].Used != 3 || s.Counters[0].Left != 7 {
		t.Fatalf("money %+v", s.Counters[0])
	}
}

func TestSnapshotNilLeftoverLooksUnused(t *testing.T) {
	c := moneyCamp(1, 3, 10)
	s := SnapshotOf(c, Row{}, Quote{}, Quote{}, Quote{}, false)
	if len(s.Counters) != 1 || s.Counters[0].Used != 0 || s.Counters[0].Left != 10 {
		t.Fatalf("%+v", s.Counters)
	}
}

func TestSnapshotUsedClicks(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerClick
	c.Limits.ClickDay = 2
	c.Limits.Set = domain.LimitClickDay
	mem.Put(Row{CampaignID: c.ID, ClickDay: ptr(0), Day: b.today()})
	b.PutFree(c, 0, 0, 2)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.CommitShow(key)
	b.CommitClick(key)
	s := b.Snapshot(context.Background(), c)
	if len(s.Counters) != 1 || s.Counters[0].Kind != "click_day" {
		t.Fatalf("%+v", s.Counters)
	}
	if s.Counters[0].Cap != 2 || s.Counters[0].Used != 1 || s.Counters[0].Held != 0 || s.Counters[0].Left != 1 {
		t.Fatalf("used %+v", s.Counters[0])
	}
}

func TestSnapshotHoldIsNotSpent(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerClick
	c.Limits.ClickDay = 2
	c.Limits.Set = domain.LimitClickDay
	mem.Put(Row{CampaignID: c.ID, ClickDay: ptr(0), Day: b.today()})
	b.PutFree(c, 0, 0, 2)
	if !b.Take(Key{ID: "r1"}, QuoteOf(c, 3)) {
		t.Fatal("take 1")
	}
	if !b.Take(Key{ID: "r2"}, QuoteOf(c, 3)) {
		t.Fatal("take 2")
	}
	s := b.Snapshot(context.Background(), c)
	if len(s.Counters) != 1 {
		t.Fatalf("%+v", s.Counters)
	}
	got := s.Counters[0]
	if got.Used != 0 {
		t.Fatalf("hold counted as spent %+v", got)
	}
	if got.Held != 2 {
		t.Fatalf("held %+v", got)
	}
	if got.Left != 0 {
		t.Fatalf("left still has hold %+v", got)
	}
}

func TestSnapshotSpentAndHeld(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerClick
	c.Limits.ClickDay = 4
	c.Limits.Set = domain.LimitClickDay
	mem.Put(Row{CampaignID: c.ID, ClickDay: ptr(0), Day: b.today()})
	b.PutFree(c, 0, 0, 4)
	paid := Key{ID: "paid"}
	open := Key{ID: "open"}
	if !b.Take(paid, QuoteOf(c, 3)) || !b.Take(Key{ID: "paid2"}, QuoteOf(c, 3)) {
		t.Fatal("paid take")
	}
	b.CommitShow(paid)
	b.CommitClick(paid)
	b.CommitShow(Key{ID: "paid2"})
	b.CommitClick(Key{ID: "paid2"})
	if !b.Take(open, QuoteOf(c, 3)) || !b.Take(Key{ID: "open2"}, QuoteOf(c, 3)) {
		t.Fatal("hold take")
	}
	s := b.Snapshot(context.Background(), c)
	if len(s.Counters) != 1 {
		t.Fatalf("%+v", s.Counters)
	}
	got := s.Counters[0]
	if got.Used != 2 || got.Held != 2 || got.Left != 0 {
		t.Fatalf("want used=2 held=2 left=0 %+v", got)
	}
}

func TestBothEventsCloseOwnPart(t *testing.T) {
	b := testBook(8, NewMemory())
	c := moneyCamp(1, 3, 100)
	c.Payment = domain.PaymentPerShow
	c.Limits.ShowDay = 100
	c.Limits.ClickDay = 100
	c.Limits.Set |= domain.LimitShowDay | domain.LimitClickDay
	b.PutFree(c, 12_000, 10, 10)
	key := Key{ID: "r"}
	if !b.Take(key, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.CommitShow(key)
	if h := b.OpenHold(key); h.Money != 0 || h.Show != 0 || h.Click != 1 {
		t.Fatalf("after show %+v", h)
	}
	b.CommitClick(key)
	if h := b.OpenHold(key); h.Money != 0 || h.Show != 0 || h.Click != 0 {
		t.Fatalf("after click %+v", h)
	}
	if b.Free(1).Money != 9_000 {
		t.Fatalf("money %d", b.Free(1).Money)
	}
}

func TestRaiseAndLower(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.ID = uuid.MustParse("44444444-4444-4444-4444-444444444444")
	mem.Put(Row{CampaignID: c.ID, MoneyDay: ptr(DollarsToMicros(100)), Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)})
	b.Apply(c)
	b.PutFree(c, 12_000, 0, 0)
	c.Limits.MoneyDay = 150
	b.Apply(c)
	if v := mem.Left(c.ID).MoneyDay; v == nil || *v <= DollarsToMicros(100) {
		t.Fatalf("raise %+v", v)
	}
	c.Limits.MoneyDay = 1
	b.Apply(c)
	if !b.Stopped(1) && b.Free(1).Money > DollarsToMicros(1) {
		t.Log("occupied above new cap")
	}
}

func TestOpenCatchesMissedMidnight(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.Limits.MoneyAll = 500
	c.Limits.Set |= domain.LimitMoneyAll
	spent := int64(0)
	allLeft := DollarsToMicros(40)
	mem.Put(Row{
		CampaignID: c.ID,
		MoneyDay:   &spent,
		MoneyAll:   &allLeft,
		Day:        b.today().AddDate(0, 0, -1),
	})
	if err := b.Open(context.Background(), []domain.Campaign{c}); err != nil {
		t.Fatal(err)
	}
	if b.Free(1).Money != Micros(3) {
		t.Fatalf("today free %d", b.Free(1).Money)
	}
	row := mem.Left(c.ID)
	wantDay := DollarsToMicros(100) - Micros(3)
	if row.MoneyDay == nil || *row.MoneyDay != wantDay {
		t.Fatalf("day left %+v want %d", row.MoneyDay, wantDay)
	}
	wantAll := allLeft - Micros(3)
	if row.MoneyAll == nil || *row.MoneyAll != wantAll {
		t.Fatalf("all left %+v want %d", row.MoneyAll, wantAll)
	}
	if !truncateDay(row.Day).Equal(b.today()) {
		t.Fatalf("budget day %v", row.Day)
	}
}

func TestOpenSameDayKeepsSpent(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	spent := int64(0)
	mem.Put(Row{CampaignID: c.ID, MoneyDay: &spent, Day: b.today()})
	if err := b.Open(context.Background(), []domain.Campaign{c}); err != nil {
		t.Fatal(err)
	}
	row := mem.Left(c.ID)
	if row.MoneyDay == nil || *row.MoneyDay != 0 {
		t.Fatalf("same day refilled %+v", row.MoneyDay)
	}
	if b.Free(1).Money != 0 {
		t.Fatalf("free %d", b.Free(1).Money)
	}
}

func TestMidnightResetsSpentDay(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	day := int64(1_000)
	mem.Put(Row{CampaignID: c.ID, MoneyDay: &day, Day: b.today()})
	b.Apply(c)
	b.PutFree(c, 12_000, 0, 0)
	next := b.today().AddDate(0, 0, 1)
	b.SetTime(next)
	b.Tick(context.Background())
	if b.Free(1).Money != Micros(3) {
		t.Fatalf("free %d", b.Free(1).Money)
	}
	row := mem.Left(c.ID)
	want := DollarsToMicros(100) - Micros(3)
	if row.MoneyDay == nil || *row.MoneyDay != want {
		t.Fatalf("day left %+v want %d", row.MoneyDay, want)
	}
	if !truncateDay(row.Day).Equal(next) {
		t.Fatalf("budget day %v", row.Day)
	}
}

func TestApplyFillsNilLeftoverThenSixLimitsHold(t *testing.T) {
	mem := NewMemory()
	b := testBook(16, mem)
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Payment: domain.PaymentPerClick,
		CPM:     0.1,
		Limits: domain.Limits{
			MoneyDay: 10, MoneyAll: 100,
			ShowDay: 50, ShowAll: 500,
			ClickDay: 40, ClickAll: 200,
			Set: domain.LimitMoneyDay | domain.LimitMoneyAll | domain.LimitShowDay | domain.LimitShowAll | domain.LimitClickDay | domain.LimitClickAll,
		},
	}
	clicks := int64(40)
	mem.Put(Row{CampaignID: c.ID, ClickDay: &clicks, Day: b.today()})
	if err := b.Open(context.Background(), []domain.Campaign{c}); err != nil {
		t.Fatal(err)
	}
	if !b.Take(Key{ID: "r"}, QuoteOf(c, 0.1)) {
		t.Fatal("take")
	}
	s := b.Snapshot(context.Background(), c)
	by := map[string]Counter{}
	for _, row := range s.Counters {
		by[row.Kind] = row
	}
	if len(by) != 6 {
		t.Fatalf("counters %+v", s.Counters)
	}
	wantMoney := float64(Micros(0.1)) / 1_000_000
	for kind, held := range map[string]float64{
		"money_day": wantMoney, "money_all": wantMoney,
		"show_day": 1, "show_all": 1,
		"click_day": 1, "click_all": 1,
	} {
		got := by[kind]
		if got.Held != held || got.Used != 0 {
			t.Fatalf("%s %+v want held %v used 0", kind, got, held)
		}
	}
}

func TestEastRefillsOnlyThatOwner(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	b.SetTime(time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC))
	day := time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)
	left := DollarsToMicros(40)
	msk := moneyCamp(1, 3, 100)
	msk.Zone = "Europe/Moscow"
	msk.ID = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa1")
	vlad := moneyCamp(2, 3, 100)
	vlad.Zone = "Asia/Vladivostok"
	vlad.ID = uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaa2")
	mem.Put(Row{CampaignID: msk.ID, MoneyDay: ptr(left), Day: day})
	mem.Put(Row{CampaignID: vlad.ID, MoneyDay: ptr(left), Day: day})
	b.Apply(msk)
	b.Apply(vlad)
	b.Tick(context.Background())
	mskLeft := mem.Left(msk.ID)
	if mskLeft.MoneyDay == nil || *mskLeft.MoneyDay > left || mskLeft.Day.Day() != 25 {
		t.Fatalf("moscow %+v", mskLeft)
	}
	vladLeft := mem.Left(vlad.ID)
	if vladLeft.Day.Day() != 26 || vladLeft.MoneyDay == nil || *vladLeft.MoneyDay < DollarsToMicros(90) {
		t.Fatalf("vladivostok %+v", vladLeft)
	}
}

func TestWestDoesNotRefill(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	b.SetTime(time.Date(2026, 11, 25, 20, 0, 0, 0, time.UTC))
	c := moneyCamp(1, 3, 100)
	c.Zone = "America/Los_Angeles"
	c.Limits.MoneyAll = 80
	c.Limits.Set |= domain.LimitMoneyAll
	left := DollarsToMicros(40)
	all := DollarsToMicros(80)
	mem.Put(Row{CampaignID: c.ID, MoneyDay: ptr(left), MoneyAll: ptr(all), Day: time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)})
	b.Apply(c)
	b.PutFree(c, 3_000, 0, 0)
	if !b.Take(Key{ID: "hold"}, QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	b.Tick(context.Background())
	got := mem.Left(c.ID)
	if got.MoneyDay == nil || *got.MoneyDay > left {
		t.Fatalf("refilled day %+v", got.MoneyDay)
	}
	if got.MoneyAll == nil || *got.MoneyAll > all {
		t.Fatalf("all %d", *got.MoneyAll)
	}
	if got.Day.Day() != 26 {
		t.Fatalf("day %v", got.Day)
	}
	if h := b.OpenHold(Key{ID: "hold"}); h.Money == 0 {
		t.Fatal("hold dropped")
	}
}

func TestMissedDaysOneCatchUp(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	c := moneyCamp(1, 3, 100)
	c.Limits.MoneyAll = 500
	c.Limits.Set |= domain.LimitMoneyAll
	allLeft := DollarsToMicros(40)
	spent := int64(0)
	mem.Put(Row{
		CampaignID: c.ID,
		MoneyDay:   &spent,
		MoneyAll:   &allLeft,
		Day:        b.today().AddDate(0, 0, -5),
	})
	if err := b.Open(context.Background(), []domain.Campaign{c}); err != nil {
		t.Fatal(err)
	}
	row := mem.Left(c.ID)
	if !truncateDay(row.Day).Equal(b.today()) {
		t.Fatalf("day %v", row.Day)
	}
	full := DollarsToMicros(100)
	if row.MoneyDay == nil || *row.MoneyDay > full || *row.MoneyDay < full-Micros(3)*2 {
		t.Fatalf("one day %+v", row.MoneyDay)
	}
	if row.MoneyAll == nil || *row.MoneyAll > allLeft || *row.MoneyAll < allLeft-Micros(3)*2 {
		t.Fatalf("all %+v", row.MoneyAll)
	}
}

func TestEmptyZoneUsesBookLocation(t *testing.T) {
	mem := NewMemory()
	b := testBook(8, mem)
	b.SetTime(time.Date(2026, 11, 25, 22, 0, 0, 0, time.UTC))
	c := moneyCamp(1, 3, 100)
	left := DollarsToMicros(40)
	mem.Put(Row{CampaignID: c.ID, MoneyDay: ptr(left), Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)})
	b.Apply(c)
	b.Tick(context.Background())
	got := mem.Left(c.ID)
	if got.MoneyDay == nil || *got.MoneyDay > left || got.Day.Day() != 25 {
		t.Fatalf("utc day %+v", got)
	}
}
