package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"ad-network/demand/internal/app/bus"
	"ad-network/demand/internal/app/cluster"
	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/stat"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/mosimosi228/kit/eventbuslocal"
)

func syncAfter(t *testing.T) {
	t.Helper()
	runAfter = func(fn func()) { fn() }
	t.Cleanup(func() { runAfter = func(fn func()) { go fn() } })
}

type countBuf struct {
	mu sync.Mutex
	n  int
}

func (c *countBuf) Add(stat.Event) {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func (c *countBuf) Flush() {}

func (c *countBuf) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func withBookStat(t *testing.T, advertise string) (*budget.Book, *stat.Memory) {
	t.Helper()
	syncAfter(t)
	s := budget.Defaults()
	s.Advertise = advertise
	s.PublicHost = "dsp.example"
	s.LossTTL = 5 * time.Second
	book := budget.New(s, budget.NewMemory())
	budget.Set(book)
	mem := stat.NewMemory(time.Minute)
	stat.Set(&stat.Runtime{Look: &stat.Lookup{Local: mem}, Loc: time.UTC})
	t.Cleanup(func() {
		budget.Set(nil)
		stat.Set(nil)
		campaignstore.Replace(nil)
		peerList = cluster.PeerURLs
		callPeer = defaultCallPeer
	})
	return book, mem
}

func TestBidWinOK(t *testing.T) {
	syncAfter(t)
	rr := httptest.NewRecorder()
	BidWin(rr, httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("win %d", rr.Code)
	}
}

func TestInternalBidWinOwner(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerShow, CPM: 3,
		Limits: domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8"})
	rr := httptest.NewRecorder()
	InternalBidWin(rr, httptest.NewRequest(http.MethodGet, "/internal/bid/win?id=bid-1", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("code %d", rr.Code)
	}
	var dto stat.BidDto
	if err := json.NewDecoder(rr.Body).Decode(&dto); err != nil {
		t.Fatal(err)
	}
	if dto.BidID != "bid-1" || dto.Advertise != "http://dsp:8" {
		t.Fatalf("%+v", dto)
	}
	book.Advance(6 * time.Second)
	book.Tick(context.Background())
	if book.OpenHold(budget.Key{ID: "bid-1"}).Money == 0 {
		t.Fatal("win should keep hold")
	}
}

func TestInternalBidWinNoDto(t *testing.T) {
	book, _ := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerShow, CPM: 3,
		Limits: domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	rr := httptest.NewRecorder()
	InternalBidWin(rr, httptest.NewRequest(http.MethodGet, "/internal/bid/win?id=bid-1", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("code %d", rr.Code)
	}
	book.Advance(6 * time.Second)
	book.Tick(context.Background())
	if book.OpenHold(budget.Key{ID: "bid-1"}).Money != 0 {
		t.Fatal("hold should expire without win")
	}
}

func TestInternalBidWinForeignAdvertise(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerShow, CPM: 3,
		Limits: domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://other:9"})
	rr := httptest.NewRecorder()
	InternalBidWin(rr, httptest.NewRequest(http.MethodGet, "/internal/bid/win?id=bid-1", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("code %d", rr.Code)
	}
	book.Advance(6 * time.Second)
	book.Tick(context.Background())
	if book.OpenHold(budget.Key{ID: "bid-1"}).Money != 0 {
		t.Fatal("foreign must not extend")
	}
}

func TestInternalBidKinds(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerClick, CPM: 3,
		Limits: domain.Limits{ClickDay: 10, Set: domain.LimitClickDay},
	}
	book.PutFree(c, 0, 0, 10)
	kinds := []struct {
		path string
		fn   func(http.ResponseWriter, *http.Request)
	}{
		{"/internal/bid/loss?id=k1", InternalBidLoss},
		{"/internal/bid/show?id=k2", InternalBidShow},
		{"/internal/bid/click?id=k3", InternalBidClick},
		{"/internal/bid/direct?id=k4", InternalBidDirect},
	}
	for i, k := range kinds {
		id := "k" + string(rune('1'+i))
		if !book.Take(budget.Key{ID: id}, budget.QuoteOf(c, 3)) {
			t.Fatal(id)
		}
		mem.Put(stat.BidDto{BidID: id, Advertise: "http://dsp:8", Payment: domain.PaymentPerClick})
		rr := httptest.NewRecorder()
		k.fn(rr, httptest.NewRequest(http.MethodGet, k.path, nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("%s %d", k.path, rr.Code)
		}
	}
}

func TestInternalBidDoesNotScanPeers(t *testing.T) {
	_, mem := withBookStat(t, "http://dsp:8")
	n := 0
	peerList = func() []string {
		n++
		return []string{"http://x"}
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8"})
	rr := httptest.NewRecorder()
	InternalBidWin(rr, httptest.NewRequest(http.MethodGet, "/internal/bid/win?id=bid-1", nil))
	if n != 0 {
		t.Fatalf("scanned %d", n)
	}
}

func TestPublicWinOnOwnerNoPeer(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerShow, CPM: 3,
		Limits: domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8"})
	hits := 0
	callPeer = func(string) (stat.BidDto, int) {
		hits++
		return stat.BidDto{}, 204
	}
	rr := httptest.NewRecorder()
	BidWin(rr, httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	if hits != 0 {
		t.Fatalf("peer %d", hits)
	}
	book.Advance(6 * time.Second)
	book.Tick(context.Background())
	if book.OpenHold(budget.Key{ID: "bid-1"}).Money == 0 {
		t.Fatal("hold")
	}
}

func TestPublicWinScansUntil200(t *testing.T) {
	_, mem := withBookStat(t, "http://recv:1")
	peerList = func() []string { return []string{"http://c", "http://a"} }
	var hits []string
	callPeer = func(raw string) (stat.BidDto, int) {
		hits = append(hits, raw)
		if strings.Contains(raw, "http://a/") {
			return stat.BidDto{BidID: "bid-1", Advertise: "http://a"}, http.StatusOK
		}
		return stat.BidDto{}, http.StatusNoContent
	}
	rr := httptest.NewRecorder()
	BidWin(rr, httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	if len(hits) != 2 || !strings.Contains(hits[0], "/internal/bid/win") {
		t.Fatalf("hits %v", hits)
	}
	if _, ok := mem.Get("bid-1"); !ok {
		t.Fatal("cache")
	}
}

func TestPublicWinSkipsSelf(t *testing.T) {
	_, _ = withBookStat(t, "http://dsp:8")
	peerList = func() []string { return []string{"http://dsp:8", "http://other"} }
	var hits []string
	callPeer = func(raw string) (stat.BidDto, int) {
		hits = append(hits, raw)
		return stat.BidDto{}, http.StatusNoContent
	}
	BidWin(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	for _, h := range hits {
		if strings.HasPrefix(h, "http://dsp:8/") {
			t.Fatalf("self %v", hits)
		}
	}
	if len(hits) != 1 {
		t.Fatalf("hits %v", hits)
	}
}

func TestReceiverCachesBidDtoFrom200(t *testing.T) {
	_, mem := withBookStat(t, "http://recv:1")
	peerList = func() []string { return []string{"http://a"} }
	callPeer = func(string) (stat.BidDto, int) {
		return stat.BidDto{BidID: "bid-1", Advertise: "http://a", CreativeID: uuid.New()}, http.StatusOK
	}
	BidWin(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	got, ok := mem.Get("bid-1")
	if !ok || got.Advertise != "http://a" {
		t.Fatalf("%+v ok %v", got, ok)
	}
}

func TestReceiverSecondEventHitsCache(t *testing.T) {
	_, mem := withBookStat(t, "http://recv:1")
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://a"})
	var hits []string
	callPeer = func(raw string) (stat.BidDto, int) {
		hits = append(hits, raw)
		return stat.BidDto{BidID: "bid-1", Advertise: "http://a"}, http.StatusOK
	}
	peerList = func() []string { return []string{"http://other"} }
	BidShow(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/bid/show?id=bid-1", nil))
	if len(hits) != 1 || !strings.Contains(hits[0], "http://a/") {
		t.Fatalf("hits %v", hits)
	}
}

func TestReceiverCache204Rescans(t *testing.T) {
	_, mem := withBookStat(t, "http://recv:1")
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dead"})
	peerList = func() []string { return []string{"http://live"} }
	var hits []string
	callPeer = func(raw string) (stat.BidDto, int) {
		hits = append(hits, raw)
		if strings.Contains(raw, "http://live/") {
			return stat.BidDto{BidID: "bid-1", Advertise: "http://live"}, http.StatusOK
		}
		return stat.BidDto{}, http.StatusNoContent
	}
	BidWin(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	if len(hits) < 2 {
		t.Fatalf("hits %v", hits)
	}
	got, ok := mem.Get("bid-1")
	if !ok || got.Advertise != "http://live" {
		t.Fatalf("%+v", got)
	}
}

func TestBidClick302FromBidDto(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerClick, CPM: 3,
		Limits:  domain.Limits{ClickDay: 10, Set: domain.LimitClickDay},
		Display: []domain.DisplayCreative{{Creative: domain.Creative{ID: cr, TargetURL: "https://ok.example/land"}}},
	}
	book.PutFree(c, 0, 0, 10)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8", CreativeID: cr})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidClick(rr, httptest.NewRequest(http.MethodGet, "/bid/click?id=bid-1", nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "https://ok.example/land" {
		t.Fatalf("loc %s", loc)
	}
}

func TestBidClickUsesSnapshotLanding(t *testing.T) {
	_, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1,
		Display: []domain.DisplayCreative{{
			Creative: domain.Creative{ID: cr, TargetURL: "https://ok.example/land?site={site_id}"},
		}},
	}
	mem.Put(stat.BidDto{
		BidID: "bid-1", Advertise: "http://dsp:8", CreativeID: cr,
		Landing: "https://snap.example/go?site=s1",
	})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidClick(rr, httptest.NewRequest(http.MethodGet, "/bid/click?id=bid-1", nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "https://snap.example/go?site=s1" {
		t.Fatalf("loc %s", loc)
	}
}

func TestBidDirectUsesSnapshotLanding(t *testing.T) {
	_, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1,
		URL: []domain.URLCreative{{
			Creative:    domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
			RedirectURL: "https://ok.example/go",
		}},
	}
	mem.Put(stat.BidDto{
		BidID: "bid-1", Advertise: "http://dsp:8", CreativeID: cr,
		Landing: "https://snap.example/direct",
	})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidDirect(rr, httptest.NewRequest(http.MethodGet, "/bid/direct?id=bid-1", nil))
	if loc := rr.Header().Get("Location"); loc != "https://snap.example/direct" {
		t.Fatalf("loc %s code %d", loc, rr.Code)
	}
}

func TestBidTrackClick204(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerClick, CPM: 3,
		Limits: domain.Limits{ClickDay: 10, Set: domain.LimitClickDay},
	}
	book.PutFree(c, 0, 0, 10)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8"})
	rr := httptest.NewRecorder()
	BidTrackClick(rr, httptest.NewRequest(http.MethodGet, "/bid/track/click?id=bid-1", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "" {
		t.Fatalf("loc %s", loc)
	}
	if book.OpenHold(budget.Key{ID: "bid-1"}).Click != 0 {
		t.Fatal("click")
	}
}

func TestBidClickPingRedirects(t *testing.T) {
	_, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1,
		Display: []domain.DisplayCreative{{
			Creative: domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
		}},
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8", CreativeID: cr})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidClick(rr, httptest.NewRequest(http.MethodGet, "/bid/click?id=bid-1&ping=1", nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "https://ok.example/land" {
		t.Fatalf("loc %s", loc)
	}
}

func TestBidClickIgnoresURLQuery(t *testing.T) {
	_, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1,
		Display: []domain.DisplayCreative{{
			Creative: domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
		}},
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8", CreativeID: cr})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidClick(rr, httptest.NewRequest(http.MethodGet, "/bid/click?id=bid-1&url=https://evil.example", nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "https://ok.example/land" {
		t.Fatalf("loc %s", loc)
	}
}

func TestBidDirect302CommitShow(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerShow, CPM: 3,
		Limits: domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
		Display: []domain.DisplayCreative{{
			Creative:    domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
			RedirectURL: "https://ok.example/go",
		}},
	}
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8", CreativeID: cr, Payment: domain.PaymentPerShow})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidDirect(rr, httptest.NewRequest(http.MethodGet, "/bid/direct?id=bid-1", nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "https://ok.example/go" {
		t.Fatalf("loc %s", loc)
	}
	if book.OpenHold(budget.Key{ID: "bid-1"}).Money != 0 {
		t.Fatal("show should close money")
	}
}

func TestBidDirect302CommitClick(t *testing.T) {
	book, mem := withBookStat(t, "http://dsp:8")
	cr := uuid.New()
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerClick, CPM: 3,
		Limits: domain.Limits{ClickDay: 10, Set: domain.LimitClickDay},
		URL: []domain.URLCreative{{
			Creative:    domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
			RedirectURL: "https://ok.example/go",
		}},
	}
	book.PutFree(c, 0, 0, 10)
	if !book.Take(budget.Key{ID: "bid-2"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-2", Advertise: "http://dsp:8", CreativeID: cr, Payment: domain.PaymentPerClick})
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BidDirect(rr, httptest.NewRequest(http.MethodGet, "/bid/direct?id=bid-2", nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if book.OpenHold(budget.Key{ID: "bid-2"}).Click != 0 {
		t.Fatal("click should close")
	}
}

func TestNoticeEmitsOnceOnOwner(t *testing.T) {
	local := eventbuslocal.Open(eventbuslocal.Options{})
	t.Cleanup(func() { _ = local.Close() })
	bus.Set(local)
	t.Cleanup(func() { bus.Set(nil) })
	book, mem := withBookStat(t, "http://dsp:8")
	c := domain.Campaign{
		BitID: 1, ID: uuid.New(), Payment: domain.PaymentPerShow, CPM: 3,
		Limits: domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	mem.Put(stat.BidDto{BidID: "bid-1", Advertise: "http://dsp:8"})
	buf := &countBuf{}
	look := &stat.Lookup{Local: mem}
	local.RegisterFanout(domain.EntityStat, stat.Handler(look, buf))
	stat.Set(&stat.Runtime{Look: look, Buf: buf, Loc: time.UTC})
	BidWin(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/bid/win?id=bid-1", nil))
	if buf.count() != 1 {
		t.Fatalf("n %d", buf.count())
	}
}
