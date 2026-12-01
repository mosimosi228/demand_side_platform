package command

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"ad-network/demand/internal/domain"
)

func TestResolveXHTMLFillsImage(t *testing.T) {
	got, err := resolve(context.Background(), CreateInput{
		Width:  1,
		Height: 1,
		XHTML:  `<a href="https://track.example/click"><img src="https://cdn.example/banner.jpg?x=1" width="300" height="250" alt="Offer"></a><img src="https://px.example/show" width="1" height="1">`,
		Pixels: json.RawMessage(`["https://ops.example/p","https://px.example/show"]`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.XHTML != "" || got.IframeURL != nil {
		t.Fatalf("markup kept %#v", got)
	}
	if got.Width != 300 || got.Height != 250 || got.ImageURL == nil || *got.ImageURL != "https://cdn.example/banner.jpg?x=1" {
		t.Fatalf("image %#v", got)
	}
	if got.MimeType == nil || *got.MimeType != "image/jpeg" {
		t.Fatalf("mime %#v", got.MimeType)
	}
	if got.RedirectURL == nil || *got.RedirectURL != "https://track.example/click" {
		t.Fatalf("click %#v", got.RedirectURL)
	}
	if got.AltText == nil || *got.AltText != "Offer" {
		t.Fatalf("alt %#v", got.AltText)
	}
	var pixels []string
	if err := json.Unmarshal(got.Pixels, &pixels); err != nil {
		t.Fatal(err)
	}
	if strings.Join(pixels, ",") != "https://ops.example/p,https://px.example/show" {
		t.Fatalf("pixels %#v", pixels)
	}
}

func TestResolveXHTMLRejectsSecondBanner(t *testing.T) {
	_, err := resolve(context.Background(), CreateInput{
		Width:  300,
		Height: 250,
		XHTML:  `<a href="https://track.example/click"><img src="https://cdn.example/a.jpg" width="300" height="250"></a><img src="https://cdn.example/b.jpg" width="728" height="90">`,
	})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("err %v", err)
	}
}
