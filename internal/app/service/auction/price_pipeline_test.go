package auction

import (
	"context"
	"testing"
	"time"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/internal/app/service/campaignprice"
	"ad-network/demand/internal/app/service/targetfilter/bitmap"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestRequestPriceReplacesCPM(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)
	campaignprice.Replace(map[uint32]map[string]map[string]float64{
		81: {"site-1": {"": 10, "spot-1": 20, "spot-low": 3}},
	})
	t.Cleanup(func() { campaignprice.Replace(nil) })

	campID := uuid.New()
	crID := uuid.New()
	auctionID := uuid.New()
	now := time.Now().Unix()
	putAuction(domain.Auction{
		ID: auctionID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 1, Payment: domain.PaymentPerShow, CampaignBits: []uint32{81},
	})
	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{{BitID: 81, Format: "display"}}, nil)
	filter.SetCampaignTargetFilter(tf)
	campaignstore.Replace(map[uint32]domain.Campaign{
		81: {
			BitID: 81, ID: campID, OwnerID: uuid.New(), Title: "Priced",
			Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 5,
			Display: []domain.DisplayCreative{{
				Creative: domain.Creative{ID: crID, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://price.example"},
				Width:    300, Height: 250, ImageURL: "http://localhost/media/price.jpg", Mime: "image/jpeg",
			}},
		},
	})

	w, h := int64(300), int64(250)
	bid := func(site, spot string, floor float64) *openrtb2.BidResponse {
		t.Helper()
		resp, err := Run(context.Background(), auctionID, withSite(&openrtb2.BidRequest{
			ID:   "price",
			Site: &openrtb2.Site{ID: site},
			Imp:  []openrtb2.Imp{{ID: "1", TagID: spot, BidFloor: floor, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	resp := bid("site-1", "spot-1", 15)
	if resp == nil || resp.SeatBid[0].Bid[0].Price != 20 {
		t.Fatalf("pair %#v", resp)
	}
	resp = bid("site-1", "other", 9)
	if resp == nil || resp.SeatBid[0].Bid[0].Price != 10 {
		t.Fatalf("site %#v", resp)
	}
	resp = bid("other-site", "", 4)
	if resp == nil || resp.SeatBid[0].Bid[0].Price != 5 {
		t.Fatalf("card %#v", resp)
	}
	if bid("site-1", "spot-low", 5) != nil {
		t.Fatal("low price should miss the floor")
	}
	stored, ok := campaignstore.Get(81)
	if !ok || stored.CPM != 5 {
		t.Fatalf("store %v %v", stored.CPM, ok)
	}
}

func TestRequestPriceWeightsChances(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)
	lowID, highID := uuid.New(), uuid.New()
	campaignprice.Replace(map[uint32]map[string]map[string]float64{
		91: {"site-1": {"": 1}},
		92: {"site-1": {"": 3}},
	})
	t.Cleanup(func() { campaignprice.Replace(nil) })

	auctionID := uuid.New()
	now := time.Now().Unix()
	creative := func(id uuid.UUID) []domain.DisplayCreative {
		return []domain.DisplayCreative{{
			Creative: domain.Creative{ID: id, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://price.example"},
			Width:    300, Height: 250, ImageURL: "http://localhost/media/price.jpg", Mime: "image/jpeg",
		}}
	}
	putAuction(domain.Auction{
		ID: auctionID, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 0.5, Payment: domain.PaymentPerShow, CampaignBits: []uint32{91, 92},
	})
	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{{BitID: 91, Format: "display"}, {BitID: 92, Format: "display"}}, nil)
	filter.SetCampaignTargetFilter(tf)
	campaignstore.Replace(map[uint32]domain.Campaign{
		91: {BitID: 91, ID: lowID, OwnerID: uuid.New(), Title: "Low", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 5, Display: creative(uuid.New())},
		92: {BitID: 92, ID: highID, OwnerID: uuid.New(), Title: "High", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 5, Display: creative(uuid.New())},
	})

	w, h := int64(300), int64(250)
	tr := trace.New(0, uuid.Nil)
	resp, err := Run(trace.With(context.Background(), tr), auctionID, withSite(&openrtb2.BidRequest{
		ID:   "weights",
		Site: &openrtb2.Site{ID: "site-1"},
		Imp:  []openrtb2.Imp{{ID: "1", BidFloor: 0.4, Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
	}))
	if err != nil || resp == nil {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	byID := map[uuid.UUID]trace.Chance{}
	for _, item := range tr.Chances {
		byID[item.CampaignID] = item
	}
	if byID[lowID].Chance != 0.25 || byID[lowID].CPM != 5 || byID[lowID].BidCPM != 1 {
		t.Fatalf("low %#v", byID[lowID])
	}
	if byID[highID].Chance != 0.75 || byID[highID].BidCPM != 3 {
		t.Fatalf("high %#v", byID[highID])
	}
}

func TestFixedAuctionIgnoresRequestPrice(t *testing.T) {
	restoreAllPipelines()
	cache.Init()
	campaignlist.Replace(nil)
	campaignprice.Replace(map[uint32]map[string]map[string]float64{
		93: {"site-1": {"": 3}},
		94: {"site-1": {"": 20}},
	})
	t.Cleanup(func() { campaignprice.Replace(nil) })

	aboveID, belowID := uuid.New(), uuid.New()
	aboveAuction, belowAuction := uuid.New(), uuid.New()
	now := time.Now().Unix()
	creative := func(id uuid.UUID) []domain.DisplayCreative {
		return []domain.DisplayCreative{{
			Creative: domain.Creative{ID: id, Status: domain.StatusActive, Weight: 1, Start: now - 60, TargetURL: "https://fixed.example"},
			Width:    300, Height: 250, ImageURL: "http://localhost/media/fixed.jpg", Mime: "image/jpeg",
		}}
	}
	putAuction(domain.Auction{
		ID: aboveAuction, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 10, FixedPrice: true, Payment: domain.PaymentPerShow, CampaignBits: []uint32{93},
	})
	putAuction(domain.Auction{
		ID: belowAuction, Format: domain.FormatDisplay, Status: domain.StatusActive,
		Floor: 10, FixedPrice: true, Payment: domain.PaymentPerShow, CampaignBits: []uint32{94},
	})
	tf := &targetfilter.CampaignTargetFilter{}
	tf.Init([]domain.CampaignBit{{BitID: 93, Format: "display"}, {BitID: 94, Format: "display"}}, nil)
	filter.SetCampaignTargetFilter(tf)
	campaignstore.Replace(map[uint32]domain.Campaign{
		93: {BitID: 93, ID: aboveID, OwnerID: uuid.New(), Title: "Above", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 15, Display: creative(uuid.New())},
		94: {BitID: 94, ID: belowID, OwnerID: uuid.New(), Title: "Below", Format: domain.FormatDisplay, Status: domain.StatusActive, Payment: domain.PaymentPerShow, CPM: 5, Display: creative(uuid.New())},
	})

	w, h := int64(300), int64(250)
	req := withSite(&openrtb2.BidRequest{
		ID:   "fixed-price",
		Site: &openrtb2.Site{ID: "site-1"},
		Imp:  []openrtb2.Imp{{ID: "1", Banner: &openrtb2.Banner{W: &w, H: &h, MIMEs: []string{"image/jpeg"}}}},
	})
	resp, err := Run(context.Background(), aboveAuction, req)
	if err != nil || resp == nil || resp.SeatBid[0].Bid[0].Price != 10 {
		t.Fatalf("above %#v err %v", resp, err)
	}
	resp, err = Run(context.Background(), belowAuction, req)
	if err != nil || resp != nil {
		t.Fatalf("below %#v err %v", resp, err)
	}
}
