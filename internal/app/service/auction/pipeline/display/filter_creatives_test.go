package display

import (
	"context"
	"testing"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestBothBannerTypesSelectNothing(t *testing.T) {
	w, h := int64(300), int64(250)
	auction := &Auction{
		BidRequest: &openrtb2.BidRequest{Imp: []openrtb2.Imp{{Banner: &openrtb2.Banner{
			W:     &w,
			H:     &h,
			BType: []openrtb2.BannerAdType{openrtb2.BannerAdTypeXHTMLBannerAd, openrtb2.BannerAdTypeIframe},
		}}}},
		CampaignBits: []uint32{7, 8},
		Campaigns: []domain.Campaign{
			{BitID: 7, Display: []domain.DisplayCreative{imageCreative()}},
			{BitID: 8, Display: []domain.DisplayCreative{iframeCreative()}},
		},
	}
	tr := trace.New(7, uuid.Nil)
	if err := FilterCreatives(trace.With(context.Background(), tr), auction); err != nil {
		t.Fatal(err)
	}
	if len(auction.Candidates) != 0 || len(auction.CampaignBits) != 0 {
		t.Fatalf("candidates %d bits %v", len(auction.Candidates), auction.CampaignBits)
	}
	if reason := tr.TakeReason(); reason != "banner.btype запрещает и XHTML-баннер, и iframe" {
		t.Fatalf("reason %q", reason)
	}
}

func TestOneBannerTypeKeepsTheOther(t *testing.T) {
	w, h := int64(300), int64(250)
	auction := &Auction{
		BidRequest: &openrtb2.BidRequest{Imp: []openrtb2.Imp{{Banner: &openrtb2.Banner{
			W:     &w,
			H:     &h,
			BType: []openrtb2.BannerAdType{openrtb2.BannerAdTypeXHTMLBannerAd},
		}}}},
		CampaignBits: []uint32{7, 8},
		Campaigns: []domain.Campaign{
			{BitID: 7, Display: []domain.DisplayCreative{imageCreative()}},
			{BitID: 8, Display: []domain.DisplayCreative{iframeCreative()}},
		},
	}
	if err := FilterCreatives(context.Background(), auction); err != nil {
		t.Fatal(err)
	}
	if len(auction.Candidates) != 1 || auction.Candidates[0].Campaign.BitID != 8 {
		t.Fatalf("kept %#v", auction.Candidates)
	}
}

func imageCreative() domain.DisplayCreative {
	return domain.DisplayCreative{
		Creative:    domain.Creative{Status: domain.StatusActive},
		Width:       300,
		Height:      250,
		ImageURL:    "https://cdn.example/banner.jpg",
		Mime:        "image/jpeg",
		RedirectURL: "https://track.example/click",
	}
}

func iframeCreative() domain.DisplayCreative {
	return domain.DisplayCreative{
		Creative:  domain.Creative{Status: domain.StatusActive},
		Width:     300,
		Height:    250,
		IframeURL: "https://cdn.example/frame.html",
	}
}
