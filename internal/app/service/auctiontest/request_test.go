package auctiontest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	mapping "ad-network/demand/internal/infra/db/maps"
	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestAlignClient(t *testing.T) {
	web := false
	app := true

	brand, inApp, origin, webview, err := alignClient("Facebook (Webview)", false, originRandom, nil)
	if err != nil || brand != "Facebook" || inApp || origin != originRandom || !webview {
		t.Fatalf("webview %q inApp=%v origin=%s webview=%v err=%v", brand, inApp, origin, webview, err)
	}

	brand, inApp, origin, webview, err = alignClient("Chrome (App)", false, originRandom, nil)
	if err != nil || brand != "Chrome" || !inApp || origin != originSpecified || webview {
		t.Fatalf("app %q inApp=%v origin=%s webview=%v err=%v", brand, inApp, origin, webview, err)
	}
	if _, _, _, _, err = alignClient("Chrome (App)", false, originSpecified, &web); !errors.Is(err, domain.ErrValidation) {
		t.Fatal(err)
	}

	brand, inApp, origin, webview, err = alignClient("Safari (Browser)", true, originRandom, nil)
	if err != nil || brand != "Safari" || inApp || origin != originSpecified || webview {
		t.Fatalf("browser %q inApp=%v origin=%s webview=%v err=%v", brand, inApp, origin, webview, err)
	}
	if _, _, _, _, err = alignClient("Safari (Browser)", true, originSpecified, &app); !errors.Is(err, domain.ErrValidation) {
		t.Fatal(err)
	}

	brand, inApp, _, webview, err = alignClient("Chrome", true, originRandom, nil)
	if err != nil || brand != "Chrome" || !inApp || webview {
		t.Fatalf("legacy %q inApp=%v webview=%v err=%v", brand, inApp, webview, err)
	}
}

func TestClientFitsInventory(t *testing.T) {
	if !clientFits("Facebook (Webview)", false) || !clientFits("Facebook (Webview)", true) {
		t.Fatal("webview")
	}
	if clientFits("Chrome (Browser)", true) || !clientFits("Chrome (Browser)", false) {
		t.Fatal("browser")
	}
	if !clientFits("Safari (App)", true) || clientFits("Safari (App)", false) {
		t.Fatal("app")
	}
	if !clientFits("Chrome", true) || !clientFits("Chrome", false) {
		t.Fatal("legacy")
	}
}

func TestMarkWebviewKeepsISP(t *testing.T) {
	device := &openrtb2.Device{Ext: []byte(`{"isp":"Rostelecom"}`)}
	markWebview(device)
	var ext map[string]any
	if err := json.Unmarshal(device.Ext, &ext); err != nil {
		t.Fatal(err)
	}
	if ext["isp"] != "Rostelecom" || ext["is_webview"] != float64(1) {
		t.Fatalf("%#v", ext)
	}
}

func TestAttachInventoryXOR(t *testing.T) {
	web := &openrtb2.BidRequest{}
	attachInventory(web, false, "site-1", "pub.example", []string{"IAB2"})
	if web.Site == nil || web.App != nil || web.Site.ID != "site-1" {
		t.Fatalf("in-web: %#v %#v", web.Site, web.App)
	}

	app := &openrtb2.BidRequest{}
	attachInventory(app, true, "app-1", "app.example", []string{"IAB9"})
	if app.App == nil || app.Site != nil || app.App.ID != "app-1" {
		t.Fatalf("in-app: %#v %#v", app.Site, app.App)
	}
}

func TestApplyPublicSecureUsesHTTPPublic(t *testing.T) {
	s := budget.Defaults()
	s.PublicHost = "127.0.0.1:2211"
	s.PublicScheme = "http"
	budget.Set(budget.New(s, budget.NewMemory()))
	t.Cleanup(func() { budget.Set(nil) })

	req := &openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "1"}}}
	applyPublicSecure(req)
	if req.Imp[0].Secure == nil || *req.Imp[0].Secure != 0 {
		t.Fatalf("secure %#v", req.Imp[0].Secure)
	}
	if budget.PublicBaseOf(req) != "http://127.0.0.1:2211" {
		t.Fatal(budget.PublicBaseOf(req))
	}

	one := int8(1)
	kept := &openrtb2.BidRequest{Imp: []openrtb2.Imp{{ID: "1", Secure: &one}}}
	applyPublicSecure(kept)
	if kept.Imp[0].Secure == nil || *kept.Imp[0].Secure != 1 {
		t.Fatal("explicit secure")
	}
}

func TestHasBidRequest(t *testing.T) {
	if hasBidRequest(nil) || hasBidRequest(json.RawMessage("  ")) || hasBidRequest(json.RawMessage("null")) {
		t.Fatal("empty bid_request should be absent")
	}
	if !hasBidRequest(json.RawMessage(`{}`)) {
		t.Fatal("empty object is a specified body")
	}
}

func TestParseBidRequestKeepsBody(t *testing.T) {
	raw := json.RawMessage(`{"id":"req-1","imp":[{"id":"1","tagid":"spot","bidfloor":1.25,"banner":{"w":300,"h":250}}],"site":{"id":"site-9","domain":"news.example"},"badv":["blocked.example"]}`)
	req, err := parseBidRequest(raw)
	if err != nil {
		t.Fatal(err)
	}
	if req.ID != "req-1" || len(req.Imp) != 1 || req.Imp[0].TagID != "spot" || req.Imp[0].BidFloor != 1.25 {
		t.Fatalf("imp: %#v", req.Imp)
	}
	if req.Site == nil || req.Site.Domain != "news.example" || req.App != nil {
		t.Fatalf("site: %#v app: %#v", req.Site, req.App)
	}
	if len(req.BAdv) != 1 || req.BAdv[0] != "blocked.example" {
		t.Fatalf("badv: %#v", req.BAdv)
	}
	if req.Imp[0].Banner == nil || req.Imp[0].Banner.W == nil || *req.Imp[0].Banner.W != 300 {
		t.Fatalf("banner: %#v", req.Imp[0].Banner)
	}
}

func TestFillImpPos(t *testing.T) {
	ctx := context.Background()
	four := int32(4)
	zero := int32(0)
	bad := int32(18)

	var shown applied
	banner := &openrtb2.Imp{}
	if err := fillImp(ctx, mapping.FormatTypeDisplay, Params{Pos: &four}, banner, &shown); err != nil {
		t.Fatal(err)
	}
	if banner.Banner == nil || banner.Banner.Pos == nil || int32(*banner.Banner.Pos) != 4 {
		t.Fatalf("banner pos: %#v", banner.Banner)
	}
	if !hasApplied(shown, "pos", "4 · В шапке страницы", originSpecified) {
		t.Fatalf("applied: %#v", shown.list)
	}

	var omitted applied
	empty := &openrtb2.Imp{}
	if err := fillImp(ctx, mapping.FormatTypeDisplay, Params{}, empty, &omitted); err != nil {
		t.Fatal(err)
	}
	if empty.Banner == nil || empty.Banner.Pos != nil {
		t.Fatal("empty position must stay out of the request")
	}
	if !hasApplied(omitted, "pos", "—", originEmpty) {
		t.Fatalf("applied empty: %#v", omitted.list)
	}

	var unknown applied
	explicitZero := &openrtb2.Imp{}
	if err := fillImp(ctx, mapping.FormatTypeVideo, Params{Pos: &zero}, explicitZero, &unknown); err != nil {
		t.Fatal(err)
	}
	if explicitZero.Video == nil || explicitZero.Video.Pos == nil || int32(*explicitZero.Video.Pos) != 0 {
		t.Fatalf("video pos: %#v", explicitZero.Video)
	}

	var nativeApplied applied
	native := &openrtb2.Imp{}
	if err := fillImp(ctx, mapping.FormatTypeNative, Params{Pos: &four}, native, &nativeApplied); err != nil {
		t.Fatal(err)
	}
	if native.Native == nil {
		t.Fatal("native missing")
	}
	var wrapped struct {
		Native struct {
			Pos *int32 `json:"pos"`
		} `json:"native"`
	}
	if err := json.Unmarshal([]byte(native.Native.Request), &wrapped); err != nil {
		t.Fatal(err)
	}
	if wrapped.Native.Pos == nil || *wrapped.Native.Pos != 4 {
		t.Fatalf("native pos: %s", native.Native.Request)
	}

	var urlApplied applied
	urlImp := &openrtb2.Imp{}
	if err := fillImp(ctx, mapping.FormatTypeUrl, Params{Pos: &four}, urlImp, &urlApplied); err != nil {
		t.Fatal(err)
	}
	if urlImp.Banner != nil || urlImp.Video != nil || urlImp.Native != nil {
		t.Fatal("url request must not carry an impression object")
	}
	for _, item := range urlApplied.list {
		if item.Key == "pos" {
			t.Fatal("url request must not report position")
		}
	}

	if err := fillImp(ctx, mapping.FormatTypeDisplay, Params{Pos: &bad}, &openrtb2.Imp{}, &applied{}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("bad pos: %v", err)
	}
}

func hasApplied(list applied, key, value, origin string) bool {
	for _, item := range list.list {
		if item.Key == key && item.Value == value && item.Origin == origin {
			return true
		}
	}
	return false
}

func TestParseBidRequestRejectsNonObject(t *testing.T) {
	for _, raw := range []string{`[]`, `"text"`, `1`, `{`} {
		_, err := parseBidRequest(json.RawMessage(raw))
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("%s: %v", raw, err)
		}
	}
}
