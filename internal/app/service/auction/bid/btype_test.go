package bid

import (
	"testing"
	"time"

	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestDisplayCreativeBType(t *testing.T) {
	image := domain.DisplayCreative{
		Creative:    domain.Creative{Status: domain.StatusActive},
		Width:       300,
		Height:      250,
		ImageURL:    "https://cdn.example/banner.jpg",
		Mime:        "image/jpeg",
		RedirectURL: "https://track.example/click",
	}
	iframe := domain.DisplayCreative{
		Creative:  domain.Creative{Status: domain.StatusActive},
		Width:     300,
		Height:    250,
		IframeURL: "https://cdn.example/frame.html",
	}
	w, h := int64(300), int64(250)
	now := time.Now().Unix()
	tests := []struct {
		name   string
		banner *openrtb2.Banner
		image  bool
		iframe bool
	}{
		{name: "empty", banner: &openrtb2.Banner{W: &w, H: &h}, image: true, iframe: true},
		{name: "block image", banner: &openrtb2.Banner{W: &w, H: &h, BType: []openrtb2.BannerAdType{openrtb2.BannerAdTypeXHTMLBannerAd}}, image: false, iframe: true},
		{name: "block iframe", banner: &openrtb2.Banner{W: &w, H: &h, BType: []openrtb2.BannerAdType{openrtb2.BannerAdTypeIframe}}, image: true, iframe: false},
		{name: "block both", banner: &openrtb2.Banner{W: &w, H: &h, BType: []openrtb2.BannerAdType{openrtb2.BannerAdTypeXHTMLBannerAd, openrtb2.BannerAdTypeIframe}}, image: false, iframe: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := DisplayCreativeOK(image, test.banner, now, nil); got != test.image {
				t.Fatalf("image %v", got)
			}
			if got := DisplayCreativeOK(iframe, test.banner, now, nil); got != test.iframe {
				t.Fatalf("iframe %v", got)
			}
			ask := domain.BannerAsk{Width: 300, Height: 250}
			for _, kind := range test.banner.BType {
				ask.Blocked = append(ask.Blocked, int32(kind))
			}
			if got := domain.DisplayFits(image, ask); got != test.image {
				t.Fatalf("fits image %v", got)
			}
			if got := domain.DisplayFits(iframe, ask); got != test.iframe {
				t.Fatalf("fits iframe %v", got)
			}
		})
	}
	both := image
	both.IframeURL = iframe.IframeURL
	banner := &openrtb2.Banner{W: &w, H: &h, BType: []openrtb2.BannerAdType{openrtb2.BannerAdTypeIframe}}
	if !DisplayCreativeOK(both, banner, time.Now().Unix(), nil) {
		t.Fatal("image url stays banner type 2 when iframe url is also set")
	}
	if domain.DisplayFits(both, domain.BannerAsk{Width: 300, Height: 250, Blocked: []int32{4}}) != true {
		t.Fatal("fits should keep an image when only iframe type is blocked")
	}
}
