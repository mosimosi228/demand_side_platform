package auction

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"ad-network/demand/internal/app/service/auction/filter"
	"ad-network/demand/internal/app/service/auction/pipeline/url"
	"ad-network/demand/internal/app/service/auction/trace"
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

func withSite(req *openrtb2.BidRequest) *openrtb2.BidRequest {
	if req != nil && req.Site == nil && req.App == nil {
		req.Site = &openrtb2.Site{ID: "test-site"}
	}
	return withCountry(req)
}

func withCountry(req *openrtb2.BidRequest) *openrtb2.BidRequest {
	if req == nil {
		return req
	}
	if req.Device == nil {
		req.Device = &openrtb2.Device{}
	}
	if req.Device.Geo == nil {
		req.Device.Geo = &openrtb2.Geo{}
	}
	if req.Device.Geo.Country == "" {
		req.Device.Geo.Country = "US"
	}
	return req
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
	resp, err := Run(context.Background(), id, withSite(&openrtb2.BidRequest{
		ID:  "req",
		Imp: []openrtb2.Imp{{ID: "1"}},
	}))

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
	resp, err := Run(context.Background(), id, withSite(&openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "1"}}}))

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
	resp, err := Run(context.Background(), id, withSite(&openrtb2.BidRequest{
		Imp: []openrtb2.Imp{{ID: "1", Video: &openrtb2.Video{Skip: &skip}}},
	}))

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
	resp, err := Run(context.Background(), id, withCountry(&openrtb2.BidRequest{
		Imp:  []openrtb2.Imp{{ID: "1"}},
		Site: &openrtb2.Site{Cat: []string{"IAB24", "IAB25-3-1"}},
	}))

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
	resp, err := Run(context.Background(), id, withCountry(&openrtb2.BidRequest{
		Imp: []openrtb2.Imp{{ID: "1"}},
		App: &openrtb2.App{Cat: []string{"IAB25-3"}},
	}))

	if err != nil || resp != nil || !called {
		t.Fatalf("resp %v err %v called %v", resp, err, called)
	}
}

func TestMissingSourcePassesCampaignWithoutSourceList(t *testing.T) {
	id := uuid.New()
	sourceID := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		CampaignBits: []uint32{1, 2},
	})
	campaignlist.Replace(nil)
	// бит 1 без списка source; бит 2 требует sourceID в вайтлисте
	campaignlist.Set(2, map[domain.ListType][]string{
		domain.ListSource: {sourceID.String()},
	}, nil)
	url.Reset()
	url.Add(url.CheckSource)
	url.Add(url.Whitelist)
	var seen []uint32
	url.Add(func(_ context.Context, urlAuction *url.Auction) error {
		seen = append([]uint32(nil), urlAuction.CampaignBits...)
		return nil
	})
	resp, err := Run(context.Background(), id, withSite(&openrtb2.BidRequest{
		Imp: []openrtb2.Imp{{ID: "1"}},
	}))

	if err != nil || resp != nil || len(seen) != 1 || seen[0] != 1 {
		t.Fatalf("resp %v err %v seen %#v", resp, err, seen)
	}
}

func TestModeratedSourcePassesNoListCampaignButDropsWhitelist(t *testing.T) {
	id := uuid.New()
	sourceID := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		CampaignBits: []uint32{1, 2},
	})
	cache.Init()
	source.Remember(domain.Source{ID: sourceID, SourceID: "src-mod", Name: "Mod", Status: domain.StatusModerated})
	campaignlist.Replace(nil)
	campaignlist.Set(2, map[domain.ListType][]string{
		domain.ListSource: {sourceID.String()},
	}, nil)
	url.Reset()
	url.Add(url.CheckSource)
	url.Add(url.Whitelist)
	var seen []uint32
	url.Add(func(_ context.Context, urlAuction *url.Auction) error {
		seen = append([]uint32(nil), urlAuction.CampaignBits...)
		return nil
	})
	resp, err := Run(context.Background(), id, withSite(&openrtb2.BidRequest{
		Imp:    []openrtb2.Imp{{ID: "1"}},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-mod","name":"Mod"}`)},
	}))

	if err != nil || resp != nil || len(seen) != 1 || seen[0] != 1 {
		t.Fatalf("resp %v err %v seen %#v", resp, err, seen)
	}
}

func TestTracedCheckSourceDoesNotCreateSource(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{
		ID:           id,
		Format:       domain.FormatURL,
		Status:       domain.StatusActive,
		CampaignBits: []uint32{1},
	})
	cache.Init()
	campaignlist.Replace(nil)
	url.Reset()
	url.Add(url.CheckSource)
	var seen []uint32
	url.Add(func(_ context.Context, urlAuction *url.Auction) error {
		seen = append([]uint32(nil), urlAuction.CampaignBits...)
		return nil
	})

	tr := trace.New(1, uuid.New())
	resp, err := Run(trace.With(context.Background(), tr), id, withSite(&openrtb2.BidRequest{
		Imp:    []openrtb2.Imp{{ID: "1"}},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"never-create-me","name":"Test"}`)},
	}))
	if err != nil || resp != nil || len(seen) != 1 || seen[0] != 1 {
		t.Fatalf("resp %v err %v seen %#v", resp, err, seen)
	}
	if _, ok := cache.PeekSource("never-create-me"); ok {
		t.Fatal("traced run must not insert or cache unknown source")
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
	resp, err := Run(context.Background(), id, withCountry(&openrtb2.BidRequest{
		Imp:    []openrtb2.Imp{{ID: "1"}},
		Site:   &openrtb2.Site{ID: "site-1"},
		Source: &openrtb2.Source{Ext: json.RawMessage(`{"id":"src-1","name":"Other"}`)},
	}))

	if err != nil {
		t.Fatal(err)
	}

	if resp != nil || len(seen) != 1 || seen[0] != 8 {
		t.Fatalf("resp %v bits %#v", resp, seen)
	}
}

func TestInventoryXORReturnsValidation(t *testing.T) {
	id := uuid.New()
	putAuction(domain.Auction{ID: id, Format: domain.FormatURL, Status: domain.StatusActive})
	_, err := Run(context.Background(), id, &openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "1"}}})
	if err == nil || !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("neither: %v", err)
	}
	_, err = Run(context.Background(), id, &openrtb2.BidRequest{
		Imp:  []openrtb2.Imp{{ID: "1"}},
		Site: &openrtb2.Site{},
		App:  &openrtb2.App{},
	})
	if err == nil || !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("both: %v", err)
	}
}
