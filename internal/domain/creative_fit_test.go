package domain

import "testing"

func TestDisplayFitsReadsCreative(t *testing.T) {
	image := DisplayCreative{Width: 300, Height: 250, ImageURL: "https://cdn/a.png", Mime: "image/png"}
	iframe := DisplayCreative{Width: 300, Height: 250, IframeURL: "https://cdn/a.html"}
	ask := BannerAsk{Width: 300, Height: 250, Mimes: []string{"image/png", "image/jpeg"}, Blocked: []int32{4}}
	if !DisplayFits(image, ask) {
		t.Fatal("png 300x250 should fit")
	}
	if DisplayFits(iframe, ask) {
		t.Fatal("iframe is blocked by the request")
	}
	if DisplayFits(image, BannerAsk{Sizes: [][2]int32{{728, 90}}}) {
		t.Fatal("creative size is not in the request")
	}
	if DisplayFits(image, BannerAsk{Width: 300, Height: 250, Blocked: []int32{2, 4}}) || DisplayFits(iframe, BannerAsk{Width: 300, Height: 250, Blocked: []int32{2, 4}}) {
		t.Fatal("both blocked banner types should reject image and iframe")
	}
	if !DisplayFits(iframe, BannerAsk{Width: 300, Height: 250, Blocked: []int32{2}}) {
		t.Fatal("blocking image type should keep iframe")
	}
	if DisplayFits(image, BannerAsk{Width: 300, Height: 250, Blocked: []int32{2}}) {
		t.Fatal("external image is banner type 2")
	}
}

func TestNativeFitsReadsAssets(t *testing.T) {
	creative := NativeCreative{Assets: []NativeAsset{
		{Code: 1, Kind: NativeTitle, Text: "Заголовок"},
		{Code: 3, Kind: NativeImage, Width: 1200, Height: 628, Mime: "image/jpeg"},
	}}
	asks := []NativeAssetAsk{
		{Code: 1, Required: true},
		{Code: 3, Required: true, Image: true, Width: 600, Height: 314},
	}
	if !NativeFits(creative, asks) {
		t.Fatal("title and 1.91 image should fit")
	}
	asks[1].Width = 1
	asks[1].Height = 1
	if NativeFits(creative, asks) {
		t.Fatal("square request must not take a wide image")
	}
	if NativeFits(creative, []NativeAssetAsk{{Code: 2, Required: true}}) {
		t.Fatal("missing required asset")
	}
}
