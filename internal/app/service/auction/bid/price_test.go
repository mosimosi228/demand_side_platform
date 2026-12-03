package bid

import (
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/app/service/campaignprice"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestStampUsesPairThenSite(t *testing.T) {
	campaignprice.Replace(map[uint32]map[string]map[string]float64{
		7: {"site-1": {"": 10, "spot-1": 20}},
	})
	t.Cleanup(func() { campaignprice.Replace(nil) })

	base := domain.Campaign{BitID: 7, CPM: 5, Limits: domain.Limits{Set: domain.LimitMoneyDay}}
	pair := StampRequestPrice(nil, domain.Auction{}, base, &openrtb2.BidRequest{
		Site: &openrtb2.Site{ID: "site-1"},
		Imp:  []openrtb2.Imp{{TagID: "spot-1"}},
	})
	if pair.CPM != 20 || base.CPM != 5 {
		t.Fatalf("pair %v base %v", pair.CPM, base.CPM)
	}
	if budget.QuoteOf(pair, pair.CPM).Money != budget.Micros(20) {
		t.Fatalf("hold %d", budget.QuoteOf(pair, pair.CPM).Money)
	}

	other := StampRequestPrice(nil, domain.Auction{}, base, &openrtb2.BidRequest{
		Site: &openrtb2.Site{ID: "site-1"},
		Imp:  []openrtb2.Imp{{TagID: "other"}},
	})
	if other.CPM != 10 {
		t.Fatalf("site %v", other.CPM)
	}

	app := StampRequestPrice(nil, domain.Auction{}, base, &openrtb2.BidRequest{
		App: &openrtb2.App{ID: "site-1"},
		Imp: []openrtb2.Imp{{TagID: "spot-1"}},
	})
	if app.CPM != 20 {
		t.Fatalf("app %v", app.CPM)
	}

	none := StampRequestPrice(nil, domain.Auction{}, base, &openrtb2.BidRequest{
		Site: &openrtb2.Site{ID: "other"},
	})
	if none.CPM != 5 {
		t.Fatalf("fallback %v", none.CPM)
	}
}

func TestStampFixedKeepsCampaignCPM(t *testing.T) {
	campaignprice.Replace(map[uint32]map[string]map[string]float64{
		7: {"site-1": {"": 20}},
	})
	t.Cleanup(func() { campaignprice.Replace(nil) })

	auction := domain.Auction{FixedPrice: true, Floor: 10}
	base := domain.Campaign{BitID: 7, CPM: 5, Limits: domain.Limits{Set: domain.LimitMoneyDay}}
	got := StampRequestPrice(nil, auction, base, &openrtb2.BidRequest{
		Site: &openrtb2.Site{ID: "site-1"},
		Imp:  []openrtb2.Imp{{TagID: "spot-1"}},
	})
	if got.CPM != 5 {
		t.Fatalf("cpm %v", got.CPM)
	}
	price := BidPriceOf(auction, got.CPM)
	if price != 10 || budget.QuoteOf(got, price).Money != budget.Micros(10) {
		t.Fatalf("price %v money %d", price, budget.QuoteOf(got, price).Money)
	}
}
