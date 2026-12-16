package bid

import (
	"encoding/json"
	"strings"
	"testing"

	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestBuildDisplayAbsoluteMediaAndClick(t *testing.T) {
	withPublicBook(t)
	owner := uuid.New()
	cr := uuid.New()
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildDisplayResponse(req, domain.Campaign{ID: uuid.New(), OwnerID: owner}, domain.DisplayCreative{
		Creative: domain.Creative{ID: cr, TargetURL: "https://offer.example/go"},
		Width:    300,
		Height:   250,
		ImageURL: "http://localhost/media/banner.jpg",
		Pixels:   []byte(`["https://advertiser.example/px"]`),
	}, 1.5, "bid-1", false)
	b := resp.SeatBid[0].Bid[0]
	if resp.SeatBid[0].Seat != owner.String() {
		t.Fatalf("seat %s", resp.SeatBid[0].Seat)
	}
	if b.ID != "bid-1" || b.ImpID != "i" || resp.ID != "r" {
		t.Fatalf("ids %+v resp %s", b, resp.ID)
	}
	if !strings.Contains(b.AdM, "https://dsp.example/media/banner.jpg") {
		t.Fatalf("media %s", b.AdM)
	}
	if !strings.Contains(b.AdM, "/bid/click") || !strings.Contains(b.AdM, "/bid/show") {
		t.Fatalf("notices %s", b.AdM)
	}
	if !strings.Contains(b.AdM, "https://advertiser.example/px") {
		t.Fatal("advertiser pixel")
	}
	if strings.Contains(b.AdM, "https://offer.example/go") {
		t.Fatal("landing in href")
	}
}

func TestBuildDisplayExpandsPixel(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{
		ID:  "r",
		Imp: []openrtb2.Imp{{ID: "i"}},
		Device: &openrtb2.Device{
			Geo: &openrtb2.Geo{Country: "us"},
		},
	}
	resp := BuildDisplayResponse(req, domain.Campaign{OwnerID: uuid.New(), Payment: domain.PaymentPerShow}, domain.DisplayCreative{
		Creative: domain.Creative{ID: uuid.New(), TargetURL: "https://offer.example/go?country={country}"},
		Width:    300,
		Height:   250,
		ImageURL: "http://localhost/media/banner.jpg",
		Pixels:   []byte(`["https://px.example/i?country={country}&cost={cost}"]`),
	}, 3, "bid-1", false)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "https://px.example/i?country=US&amp;cost=0.003") {
		t.Fatalf("pixel %s", adm)
	}
	if strings.Contains(adm, "{country}") || strings.Contains(adm, "https://offer.example/go") {
		t.Fatalf("template leaked %s", adm)
	}
	if !strings.Contains(adm, "/bid/click") {
		t.Fatal("click")
	}
}

func TestBuildPreviewExpandsLanding(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{
		ID:     "r",
		Imp:    []openrtb2.Imp{{ID: "i"}},
		Device: &openrtb2.Device{Geo: &openrtb2.Geo{Country: "us"}},
	}
	resp := BuildDisplayResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.DisplayCreative{
		Creative: domain.Creative{ID: uuid.New(), TargetURL: "https://offer.example/go?country={country}"},
		Width:    300,
		Height:   250,
		ImageURL: "http://localhost/media/banner.jpg",
	}, 1, "bid-1", true)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "https://offer.example/go?country=US") {
		t.Fatalf("landing %s", adm)
	}
	if strings.Contains(adm, "{country}") || strings.Contains(adm, "/bid/click") {
		t.Fatalf("%s", adm)
	}
}

func TestBuildDisplayIframeKeepsForeignClick(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildDisplayResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.DisplayCreative{
		Creative:  domain.Creative{ID: uuid.New(), TargetURL: "https://offer.example/go"},
		Width:     300,
		Height:    250,
		IframeURL: "https://cdn.example/frame.html",
	}, 1, "bid-1", false)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, `src="https://cdn.example/frame.html"`) {
		t.Fatalf("iframe %s", adm)
	}
	if !strings.Contains(adm, "/bid/show") {
		t.Fatal("show")
	}
}

func TestBuildVideoInlineRewritesMedia(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildVideoResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.VideoCreative{
		Creative:    domain.Creative{ID: uuid.New(), TargetURL: "https://vid.example"},
		VastURL:     "http://localhost/media/clip.mp4",
		Mimes:       []string{"video/mp4"},
		Duration:    15,
		RedirectURL: "https://vid.example/go",
	}, 1, "bid-1", false)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "https://dsp.example/media/clip.mp4") || !strings.Contains(adm, "<InLine>") {
		t.Fatalf("%s", adm)
	}
	if !strings.Contains(adm, "/bid/click") || !strings.Contains(adm, "/bid/show") {
		t.Fatal("notices")
	}
}

func TestBuildVideoWrapperKeepsTag(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildVideoResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.VideoCreative{
		Creative: domain.Creative{ID: uuid.New()},
		VastURL:  "https://ssp.example/vast.xml",
	}, 1, "bid-1", false)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "https://ssp.example/vast.xml") || !strings.Contains(adm, "<Wrapper>") {
		t.Fatalf("%s", adm)
	}
	if !strings.Contains(adm, "ClickTracking") || !strings.Contains(adm, "/bid/track/click") || strings.Contains(adm, "ping=") {
		t.Fatal("track")
	}
}

func TestBuildNativeAbsolute(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildNativeResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.NativeCreative{
		Creative:      domain.Creative{ID: uuid.New(), TargetURL: "https://nat.example"},
		LinkURL:       "https://nat.example/offer",
		ClickTrackers: []string{"https://advertiser.example/clk"},
		Assets: []domain.NativeAsset{
			{Kind: domain.NativeTitle, Required: true, Text: "Hello"},
			{Kind: domain.NativeImage, Required: true, ImageURL: "http://localhost/media/nat.jpg", Width: 600, Height: 314},
		},
	}, nil, 1, "bid-1", false)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "https://dsp.example/media/nat.jpg") {
		t.Fatalf("media %s", adm)
	}
	if !strings.Contains(adm, "/bid/click") || !strings.Contains(adm, "https://advertiser.example/clk") {
		t.Fatal("link")
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(adm), &body); err != nil {
		t.Fatal(err)
	}
}

func TestBuildURLDirect(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildURLResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.URLCreative{
		Creative:    domain.Creative{ID: uuid.New(), TargetURL: "https://pop.example"},
		RedirectURL: "https://pop.example/go",
	}, 1, "bid-1", false)
	b := resp.SeatBid[0].Bid[0]
	if !strings.Contains(b.AdM, "https://dsp.example/bid/direct?") {
		t.Fatalf("adm %s", b.AdM)
	}
	var ext map[string]string
	if err := json.Unmarshal(b.Ext, &ext); err != nil {
		t.Fatal(err)
	}
	if ext["target_url"] != "https://pop.example" || ext["tab_behavior"] != "redirect_302" {
		t.Fatalf("%v", ext)
	}
}

func TestBuildPreviewKeepsLanding(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	cr := domain.DisplayCreative{
		Creative: domain.Creative{ID: uuid.New(), TargetURL: "https://offer.example/go"},
		Width:    300,
		Height:   250,
		ImageURL: "http://localhost/media/banner.jpg",
	}
	resp := BuildDisplayResponse(req, domain.Campaign{OwnerID: uuid.New()}, cr, 1, "bid-1", true)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "https://offer.example/go") {
		t.Fatal("landing")
	}
	if strings.Contains(adm, "/bid/win") || strings.Contains(adm, "/bid/click") || strings.Contains(adm, "/budget/") {
		t.Fatalf("live %s", adm)
	}
	if !strings.Contains(adm, "https://dsp.example/media/banner.jpg") {
		t.Fatalf("media %s", adm)
	}
	if resp.SeatBid[0].Bid[0].NURL != "" {
		t.Fatal("nurl")
	}
}

func TestBuildDisplayBidPaths(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildDisplayResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.DisplayCreative{
		Creative: domain.Creative{ID: uuid.New(), TargetURL: "https://offer.example/go"},
		Width:    300,
		Height:   250,
		ImageURL: "http://localhost/media/banner.jpg",
	}, 1, "bid-1", false)
	adm := resp.SeatBid[0].Bid[0].AdM
	if !strings.Contains(adm, "/bid/click") || !strings.Contains(adm, "/bid/show") {
		t.Fatalf("%s", adm)
	}
}

func TestPreviewStripsBidCallbacks(t *testing.T) {
	withPublicBook(t)
	req := &openrtb2.BidRequest{ID: "r", Imp: []openrtb2.Imp{{ID: "i"}}}
	resp := BuildDisplayResponse(req, domain.Campaign{OwnerID: uuid.New()}, domain.DisplayCreative{
		Creative: domain.Creative{ID: uuid.New(), TargetURL: "https://offer.example/go"},
		Width:    300,
		Height:   250,
		ImageURL: "/media/banner.jpg",
	}, 1, "bid-1", true)
	adm := resp.SeatBid[0].Bid[0].AdM
	for _, p := range []string{"/bid/win", "/bid/loss", "/bid/show", "/bid/click", "/bid/direct"} {
		if strings.Contains(adm, p) {
			t.Fatalf("%s in %s", p, adm)
		}
	}
	if resp.SeatBid[0].Bid[0].NURL != "" || resp.SeatBid[0].Bid[0].LURL != "" {
		t.Fatal("nurl")
	}
}
