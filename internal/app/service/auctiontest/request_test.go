package auctiontest

import (
	"testing"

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
