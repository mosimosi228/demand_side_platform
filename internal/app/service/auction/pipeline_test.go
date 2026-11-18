package auction

import (
	"context"
	"encoding/json"
	"testing"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/url"
	"ad-network/demand/internal/app/service/campaignlist"
	"ad-network/demand/internal/app/service/source"
	"ad-network/demand/internal/domain"
	"ad-network/demand/internal/infra/cache"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

type stubFilter struct {
	url []uint32
}

func (s stubFilter) Init([]domain.CampaignBit, []domain.CampaignTarget) {}

func (s stubFilter) MatchURL(domain.URLBidRequestFacts) []uint32 { return s.url }

func (s stubFilter) MatchVideo(domain.VideoBidRequestFacts) []uint32 { return nil }

func (s stubFilter) MatchNative(domain.NativeBidRequestFacts) []uint32 { return nil }

func (s stubFilter) MatchDisplay(domain.DisplayBidRequestFacts) []uint32 { return nil }

func putAuction(auction domain.Auction) {
	cache.Init()
	_, _ = cache.Auction(auction.ID, func() (domain.Auction, error) {
		return auction, nil
	})
}

func TestURLPipelineUsesOnlyURLFacts(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		CampaignBits: []uint32{1, 2, 3},
	})
	url.Reset()
	filter.SetCampaignTargetFilter(stubFilter{url: []uint32{2, 9}})
	url.Add(url.FilterRequestTargets)
	var seen []uint32
	url.Add(func(_ context.Context, urlAuction *url.Auction) error {
		seen = append([]uint32(nil), urlAuction.CampaignBits...)
		return nil
	})
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{
		ID:  "req",
		Imp: []openrtb2.Imp{{ID: "1"}},
	})

	if err != nil {
		t.Fatal(err)
	}

	if resp != nil {
		t.Fatal("no seat yet")
	}

	if len(seen) != 1 || seen[0] != 2 {
		t.Fatalf("bits %#v", seen)
	}
}

func TestInactiveAuctionDoesNotRun(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{ID: id, Format: domain.FormatURL, Status: domain.StatusInactive})
	url.Reset()
	filter.SetCampaignTargetFilter(stubFilter{url: []uint32{1}})
	url.Add(url.FilterRequestTargets)
	called := false
	url.Add(func(context.Context, *url.Auction) error {
		called = true
		return nil
	})
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "1"}}})

	if err != nil || resp != nil || called {
		t.Fatalf("resp %v err %v called %v", resp, err, called)
	}
}

func TestVideoRequestDoesNotEnterURLPipeline(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatVideo,
		Status:       domain.StatusActive,
		CampaignBits: []uint32{1},
	})
	url.Reset()
	filter.SetCampaignTargetFilter(stubFilter{})
	called := false
	url.Add(func(context.Context, *url.Auction) error {
		called = true
		return nil
	})
	skip := int8(1)
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{
		Imp: []openrtb2.Imp{{ID: "1", Video: &openrtb2.Video{Skip: &skip}}},
	})

	if err != nil || resp != nil || called {
		t.Fatalf("resp %v err %v called %v", resp, err, called)
	}
}

func TestAdultSiteDoesNotEnterMainstreamAuction(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		Categories:   domain.CategoryIAB24,
		CampaignBits: []uint32{1},
	})
	url.Reset()
	url.Add(url.CheckAuctionCategories)
	called := false
	url.Add(func(context.Context, *url.Auction) error {
		called = true
		return nil
	})
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{
		Imp:  []openrtb2.Imp{{ID: "1"}},
		Site: &openrtb2.Site{Cat: []string{"IAB24", "IAB25-3-1"}},
	})

	if err != nil || resp != nil || called {
		t.Fatalf("resp %v err %v called %v", resp, err, called)
	}
}

func TestAdultAppEntersAdultAuction(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{
		ID:         id,
		Format:     domain.FormatURL,
		Status:     domain.StatusActive,
		Categories: domain.CategoryIAB25_3,
	})
	url.Reset()
	url.Add(url.CheckAuctionCategories)
	called := false
	url.Add(func(context.Context, *url.Auction) error {
		called = true
		return nil
	})
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{
		Imp: []openrtb2.Imp{{ID: "1"}},
		App: &openrtb2.App{Cat: []string{"IAB25-3"}},
	})

	if err != nil || resp != nil || !called {
		t.Fatalf("resp %v err %v called %v", resp, err, called)
	}
}

func TestMissingSourceSelectsNoCampaigns(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		CampaignBits: []uint32{1},
	})
	url.Reset()
	url.Add(url.CheckSource)
	called := false
	url.Add(func(context.Context, *url.Auction) error {
		called = true
		return nil
	})
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{
		Imp: []openrtb2.Imp{{ID: "1"}},
	})

	if err != nil || resp != nil || called {
		t.Fatalf("resp %v err %v called %v", resp, err, called)
	}
}

func TestActiveSourceWhitelistKeepsCampaign(t *testing.T) {
	id := uuid.New()
	sourceID := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		Categories:   domain.CategoryIAB24,
		CampaignBits: []uint32{8},
	})
	cache.Init()
	source.Remember(domain.Source{ID: sourceID, SourceID: "src-1", Name: "One", Status: domain.StatusActive})
	campaignlist.Replace(nil)
	campaignlist.Set(8, map[domain.ListType][]string{
		domain.ListSite: {"site-1"},
	}, nil)
	url.Reset()
	url.Add(url.CheckSource)
	url.Add(url.Whitelist)
	var seen []uint32
	url.Add(func(_ context.Context, urlAuction *url.Auction) error {
		seen = append([]uint32(nil), urlAuction.CampaignBits...)
		return nil
	})
	resp, err := Run(context.Background(), id, &openrtb2.BidRequest{
		Imp:    []openrtb2.Imp{{ID: "1"}},
		Site:   &openrtb2.Site{ID: "site-1"},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-1","name":"Other"}`)},
	})

	if err != nil {
		t.Fatal(err)
	}

	if resp != nil || len(seen) != 1 || seen[0] != 8 {
		t.Fatalf("resp %v bits %#v", resp, seen)
	}
}
