package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

func TestBudgetWinLossImmediate(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	defer func() { runAfter = func(fn func()) { go fn() } }()

	rr := httptest.NewRecorder()
	BudgetWin(rr, httptest.NewRequest(http.MethodGet, "/budget/win?id=bid-1", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("win %d", rr.Code)
	}
	rr = httptest.NewRecorder()
	BudgetLoss(rr, httptest.NewRequest(http.MethodGet, "/budget/loss?id=bid-1", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("loss %d", rr.Code)
	}
	rr = httptest.NewRecorder()
	BudgetShow(rr, httptest.NewRequest(http.MethodGet, "/budget/show?id=bid-1", nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("show %d", rr.Code)
	}
}

func TestBudgetClickRedirectIgnoresQueryURL(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	defer func() {
		runAfter = func(fn func()) { go fn() }
		campaignstore.Replace(nil)
	}()
	cr := uuid.New()
	campaignstore.Replace(map[uint32]domain.Campaign{
		1: {
			BitID: 1,
			Display: []domain.DisplayCreative{{
				Creative: domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
			}},
		},
	})
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/budget/click?id=bid-1&cr="+cr.String()+"&url=https://evil.example", nil)
	BudgetClick(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "https://ok.example/land" {
		t.Fatalf("loc %s", loc)
	}
}

func TestBudgetClickPingNoRedirect(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	defer func() { runAfter = func(fn func()) { go fn() } }()
	rr := httptest.NewRecorder()
	BudgetClick(rr, httptest.NewRequest(http.MethodGet, "/budget/click?id=bid-1&ping=1&cr="+uuid.NewString(), nil))
	if rr.Code != http.StatusNoContent {
		t.Fatalf("code %d", rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != "" {
		t.Fatalf("loc %s", loc)
	}
}

func TestBudgetOpenRedirectByPayment(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	defer func() {
		runAfter = func(fn func()) { go fn() }
		budget.Set(nil)
		campaignstore.Replace(nil)
	}()
	cr := uuid.New()
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Payment: domain.PaymentPerShow,
		CPM:     3,
		Limits:  domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
		Display: []domain.DisplayCreative{{
			Creative:    domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
			RedirectURL: "https://ok.example/go",
		}},
	}
	s := budget.Defaults()
	s.Advertise = "http://peer"
	s.PublicHost = "dsp.example"
	book := budget.New(s, budget.NewMemory())
	book.PutFree(c, 12_000, 0, 0)
	if !book.Take(budget.Key{ID: "bid-1"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	budget.Set(book)
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BudgetOpen(rr, httptest.NewRequest(http.MethodGet, "/budget/open?id=bid-1&cr="+cr.String(), nil))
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

func TestBudgetOpenClickPayment(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	defer func() {
		runAfter = func(fn func()) { go fn() }
		budget.Set(nil)
		campaignstore.Replace(nil)
	}()
	cr := uuid.New()
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Payment: domain.PaymentPerClick,
		CPM:     3,
		Limits:  domain.Limits{ClickDay: 10, Set: domain.LimitClickDay},
		URL: []domain.URLCreative{{
			Creative:    domain.Creative{ID: cr, TargetURL: "https://ok.example/land"},
			RedirectURL: "https://ok.example/go",
		}},
	}
	s := budget.Defaults()
	s.Advertise = "http://peer"
	s.PublicHost = "dsp.example"
	book := budget.New(s, budget.NewMemory())
	book.PutFree(c, 0, 0, 10)
	if !book.Take(budget.Key{ID: "bid-2"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	budget.Set(book)
	campaignstore.Replace(map[uint32]domain.Campaign{1: c})
	rr := httptest.NewRecorder()
	BudgetOpen(rr, httptest.NewRequest(http.MethodGet, "/budget/open?id=bid-2&cr="+cr.String(), nil))
	if rr.Code != http.StatusFound {
		t.Fatalf("code %d", rr.Code)
	}
	if book.OpenHold(budget.Key{ID: "bid-2"}).Click != 0 {
		t.Fatal("click should close")
	}
}

func TestForwardLeavesPeerShards(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	oldHop := hop
	defer func() {
		hop = oldHop
		runAfter = func(fn func()) { go fn() }
		budget.Set(nil)
	}()

	s := budget.Defaults()
	s.Advertise = "http://peer"
	peer := budget.New(s, budget.NewMemory())
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Payment: domain.PaymentPerShow,
		CPM:     3,
		Limits:  domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	peer.PutFree(c, 12_000, 0, 0)
	if !peer.Take(budget.Key{ID: "r"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	budget.Set(peer)
	before := peer.Free(1).Money

	var hops []string
	hop = func(raw string) { hops = append(hops, raw) }
	rr := httptest.NewRecorder()
	BudgetLoss(rr, httptest.NewRequest(http.MethodGet, "/budget/loss?id=r&s=http://owner:9", nil))
	if peer.Free(1).Money != before {
		t.Fatal("peer shards")
	}
	if len(hops) != 1 || !strings.Contains(hops[0], "hop=1") {
		t.Fatalf("hops %v", hops)
	}

	hops = nil
	BudgetLoss(rr, httptest.NewRequest(http.MethodGet, "/budget/loss?id=r&s=http://owner:9&hop=1", nil))
	if len(hops) != 0 {
		t.Fatalf("second hop %v", hops)
	}
}

func TestDeadOwnerDoesNotMovePeer(t *testing.T) {
	runAfter = func(fn func()) { fn() }
	defer func() {
		runAfter = func(fn func()) { go fn() }
		budget.Set(nil)
		hop = hopOwner
	}()
	s := budget.Defaults()
	s.Advertise = "http://peer"
	peer := budget.New(s, budget.NewMemory())
	c := domain.Campaign{
		BitID:   1,
		ID:      uuid.New(),
		Payment: domain.PaymentPerShow,
		CPM:     3,
		Limits:  domain.Limits{MoneyDay: 100, Set: domain.LimitMoneyDay},
	}
	peer.PutFree(c, 12_000, 0, 0)
	if !peer.Take(budget.Key{ID: "r"}, budget.QuoteOf(c, 3)) {
		t.Fatal("take")
	}
	budget.Set(peer)
	before := peer.Free(1).Money
	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	rr := httptest.NewRecorder()
	BudgetLoss(rr, httptest.NewRequest(http.MethodGet, "/budget/loss?id=r&s="+closed.URL, nil))
	if peer.Free(1).Money != before {
		t.Fatal("dead owner")
	}
}
