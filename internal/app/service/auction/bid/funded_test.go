package bid

import (
	"context"
	"testing"
	"time"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestPickFundedSkipsBroke(t *testing.T) {
	cpms := []float64{1000, 3}
	var seen []int
	idx := PickFunded(cpms, func(i int) bool {
		seen = append(seen, i)
		return i != 0
	})
	if idx != 1 {
		t.Fatalf("idx %d seen %v", idx, seen)
	}
	if len(seen) < 2 || seen[0] != 0 {
		t.Fatalf("first should be brand %v", seen)
	}
}

func TestPickFundedEmpty(t *testing.T) {
	if PickFunded(nil, func(int) bool { return true }) != -1 {
		t.Fatal("empty")
	}
}

func TestPickFundedCampaignEmptyRequestStillBids(t *testing.T) {
	camps := []domain.Campaign{{BitID: 1, CPM: 3, Status: domain.StatusActive}}
	idx, bidID := PickFundedCampaign(nil, domain.Auction{}, camps)
	if idx != 0 || bidID == "" {
		t.Fatalf("idx %d id %s", idx, bidID)
	}
}

func TestPassCampaignStopped(t *testing.T) {
	s := budget.Defaults()
	b := budget.New(s, budget.NewMemory())
	c := domain.Campaign{
		BitID:   7,
		ID:      uuid.New(),
		OwnerID: uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerShow,
		CPM:     3,
		Limits:  domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	b.PutFree(c, 0, 0, 0)
	budget.Set(b)
	t.Cleanup(func() { budget.Set(nil) })
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerShow}
	if PassCampaign(nil, 7, c, true, a, &openrtb2.BidRequest{}) {
		t.Fatal("stopped")
	}
}

func TestPassCampaignNoOwner(t *testing.T) {
	c := domain.Campaign{
		BitID:   7,
		ID:      uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerShow,
		CPM:     3,
	}
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerShow}
	if PassCampaign(nil, 7, c, true, a, &openrtb2.BidRequest{}) {
		t.Fatal("owner")
	}
}

func TestPickFundedClickDayTwoWithoutNurlReleases(t *testing.T) {
	book := budget.New(budget.Defaults(), budget.NewMemory())
	book.SetTime(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerClick,
		CPM:     3,
		Limits:  domain.Limits{ClickDay: 2, Set: domain.LimitClickDay},
	}
	book.PutFree(c, 0, 0, 2)
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	pick := func() int {
		idx, _ := PickFundedCampaign(nil, a, []domain.Campaign{c})
		return idx
	}
	if pick() != 0 || pick() != 0 {
		t.Fatal("first two")
	}
	s := book.Snapshot(context.Background(), c)
	if len(s.Counters) != 1 || s.Counters[0].Used != 0 || s.Counters[0].Held != 2 {
		t.Fatalf("hold not spend %+v", s.Counters)
	}
	book.Advance(6 * time.Second)
	book.Tick(context.Background())
	s = book.Snapshot(context.Background(), c)
	if s.Counters[0].Held != 0 {
		t.Fatalf("loss ttl should release %+v", s.Counters[0])
	}
	if pick() != 0 {
		t.Fatal("third after release")
	}
}

func TestPickFundedClickDayTwoAfterNurlKeepsHold(t *testing.T) {
	book := budget.New(budget.Defaults(), budget.NewMemory())
	book.SetTime(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerClick,
		CPM:     3,
		Limits:  domain.Limits{ClickDay: 2, Set: domain.LimitClickDay},
	}
	book.PutFree(c, 0, 0, 2)
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	pick := func() int {
		idx, bidID := PickFundedCampaign(nil, a, []domain.Campaign{c})
		if idx >= 0 {
			book.ExtendWin(budget.Key{ID: bidID})
		}
		return idx
	}
	if pick() != 0 || pick() != 0 {
		t.Fatal("first two")
	}
	book.Advance(6 * time.Second)
	book.Tick(context.Background())
	s := book.Snapshot(context.Background(), c)
	if s.Counters[0].Held != 2 || s.Counters[0].Used != 0 {
		t.Fatalf("nurl keeps hold %+v", s.Counters[0])
	}
	if pick() != -1 {
		t.Fatal("third while nurl hold")
	}
}

func TestPickFundedHoldsAllSixLimits(t *testing.T) {
	mem := budget.NewMemory()
	book := budget.New(budget.Defaults(), mem)
	book.SetTime(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerClick,
		CPM:     3,
		Limits: domain.Limits{
			MoneyDay: 10, MoneyAll: 100,
			ShowDay: 50, ShowAll: 500,
			ClickDay: 20, ClickAll: 200,
			Set: domain.LimitMoneyDay | domain.LimitMoneyAll | domain.LimitShowDay | domain.LimitShowAll | domain.LimitClickDay | domain.LimitClickAll,
		},
	}
	md, ma := budget.DollarsToMicros(10), budget.DollarsToMicros(100)
	sd, sa, cd, ca := int64(50), int64(500), int64(20), int64(200)
	mem.Put(budget.Row{
		CampaignID: c.ID, MoneyDay: &md, MoneyAll: &ma,
		ShowDay: &sd, ShowAll: &sa, ClickDay: &cd, ClickAll: &ca,
		Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC),
	})
	book.Apply(c)
	book.Tick(context.Background())
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	if idx, _ := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != 0 {
		t.Fatal("pick")
	}
	s := book.Snapshot(context.Background(), c)
	by := map[string]budget.Counter{}
	for _, row := range s.Counters {
		by[row.Kind] = row
	}
	if len(by) != 6 {
		t.Fatalf("counters %+v", s.Counters)
	}
	wantMoney := float64(budget.Micros(3)) / 1_000_000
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

func TestApplyAllGrantsNewMoneyLimit(t *testing.T) {
	mem := budget.NewMemory()
	book := budget.New(budget.Defaults(), mem)
	book.SetTime(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerClick,
		CPM:     3,
		Limits:  domain.Limits{ClickDay: 10, Set: domain.LimitClickDay},
	}
	clicks, money := int64(10), budget.DollarsToMicros(10)
	mem.Put(budget.Row{CampaignID: c.ID, ClickDay: &clicks, MoneyDay: &money, Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)})
	book.Apply(c)
	book.PutFree(c, 0, 0, 10)
	c.Limits.MoneyDay = 10
	c.Limits.Set |= domain.LimitMoneyDay
	book.ApplyAll([]domain.Campaign{c})
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	if idx, _ := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != 0 {
		t.Fatal("pick after applyall tick")
	}
	s := book.Snapshot(context.Background(), c)
	var moneyHeld, clickHeld float64
	for _, row := range s.Counters {
		switch row.Kind {
		case "money_day":
			moneyHeld = row.Held
		case "click_day":
			clickHeld = row.Held
		}
	}
	if moneyHeld != float64(budget.Micros(3))/1_000_000 || clickHeld != 1 {
		t.Fatalf("money %v click %v counters %+v", moneyHeld, clickHeld, s.Counters)
	}
}

func TestPickFundedSmallCPMHoldsMoneyAndClick(t *testing.T) {
	mem := budget.NewMemory()
	book := budget.New(budget.Defaults(), mem)
	book.SetTime(time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC))
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatURL,
		Payment: domain.PaymentPerClick,
		CPM:     0.1,
		Limits:  domain.Limits{MoneyDay: 10, ClickDay: 40, Set: domain.LimitMoneyDay | domain.LimitClickDay},
	}
	clicks := int64(40)
	mem.Put(budget.Row{CampaignID: c.ID, ClickDay: &clicks, Day: time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)})
	if err := book.Open(context.Background(), []domain.Campaign{c}); err != nil {
		t.Fatal(err)
	}
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatURL, Payment: domain.PaymentPerClick}
	if idx, _ := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != 0 {
		t.Fatal("pick")
	}
	s := book.Snapshot(context.Background(), c)
	var moneyHeld, clickHeld, moneyUsed float64
	for _, row := range s.Counters {
		switch row.Kind {
		case "money_day":
			moneyHeld, moneyUsed = row.Held, row.Used
		case "click_day":
			clickHeld = row.Held
		}
	}
	want := float64(budget.Micros(0.1)) / 1_000_000
	if moneyHeld != want || moneyUsed != 0 || clickHeld != 1 {
		t.Fatalf("money held %v used %v click %v want money %v", moneyHeld, moneyUsed, clickHeld, want)
	}
}

func TestFixedPriceQuote(t *testing.T) {
	c := domain.Campaign{
		BitID:   1,
		CPM:     5,
		Payment: domain.PaymentPerShow,
		Limits:  domain.Limits{MoneyDay: 10, Set: domain.LimitMoneyDay},
	}
	price := BidPriceOf(domain.Auction{FixedPrice: true, Floor: 1.5}, c.CPM)
	q := budget.QuoteOf(c, price)
	if q.Money != budget.Micros(1.5) {
		t.Fatalf("floor %d", q.Money)
	}
}

func restoreWallet(t *testing.T) {
	t.Helper()
	prevReserve := walletReserve
	prevRelease := walletRelease
	t.Cleanup(func() {
		walletReserve = prevReserve
		walletRelease = prevRelease
	})
}

func clickCamp() domain.Campaign {
	return domain.Campaign{
		BitID:   3,
		ID:      uuid.New(),
		OwnerID: uuid.New(),
		Status:  domain.StatusActive,
		Format:  domain.FormatDisplay,
		Payment: domain.PaymentPerClick,
		CPM:     3,
		Limits:  domain.Limits{ClickDay: 1, Set: domain.LimitClickDay},
	}
}

func TestPickFundedReleasesLimitWhenWalletRefuses(t *testing.T) {
	restoreWallet(t)
	book := budget.New(budget.Defaults(), budget.NewMemory())
	c := clickCamp()
	book.PutFree(c, 0, 0, 1)
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	var released []string
	walletReserve = func(uuid.UUID, uuid.UUID, string, domain.Payment, int64) bool { return false }
	walletRelease = func(id string) { released = append(released, id) }
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	if idx, _ := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != -1 {
		t.Fatal("won without money")
	}
	if len(released) == 0 {
		t.Fatal("wallet release")
	}
	walletReserve = func(user, campaign uuid.UUID, bidID string, payment domain.Payment, micros int64) bool {
		if micros != budget.Micros(3) {
			t.Fatalf("micros %d", micros)
		}
		return true
	}
	if idx, id := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != 0 || id == "" {
		t.Fatalf("limit was not returned idx %d id %s", idx, id)
	}
}

func TestPickFundedKeepsWalletReserve(t *testing.T) {
	restoreWallet(t)
	book := budget.New(budget.Defaults(), budget.NewMemory())
	c := clickCamp()
	book.PutFree(c, 0, 0, 1)
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	walletReserve = func(uuid.UUID, uuid.UUID, string, domain.Payment, int64) bool { return true }
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	if idx, id := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != 0 || id == "" {
		t.Fatal("first bid")
	}
	if idx, _ := PickFundedCampaign(nil, a, []domain.Campaign{c}); idx != -1 {
		t.Fatal("second bid should stay on the limit hold")
	}
}

func TestPickFundedTraceNamesMissingMoney(t *testing.T) {
	restoreWallet(t)
	book := budget.New(budget.Defaults(), budget.NewMemory())
	c := clickCamp()
	book.PutFree(c, 0, 0, 1)
	budget.Set(book)
	t.Cleanup(func() { budget.Set(nil) })
	walletReserve = func(uuid.UUID, uuid.UUID, string, domain.Payment, int64) bool { return false }
	tr := trace.New(c.BitID, c.ID)
	a := domain.Auction{Status: domain.StatusActive, Format: domain.FormatDisplay, Payment: domain.PaymentPerClick}
	if idx, _ := PickFundedCampaign(tr, a, []domain.Campaign{c}); idx != -1 {
		t.Fatal("won")
	}
	if tr.TakeReason() != reasonNoMoney {
		t.Fatal("reason")
	}
}
