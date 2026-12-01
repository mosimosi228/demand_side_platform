package auctiontest

import (
	"encoding/json"
	"errors"
	"testing"

	"ad-network/demand/internal/app/service/budget"
	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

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

func TestParseBidRequestRejectsNonObject(t *testing.T) {
	for _, raw := range []string{`[]`, `"text"`, `1`, `{`} {
		_, err := parseBidRequest(json.RawMessage(raw))
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("%s: %v", raw, err)
		}
	}
}
