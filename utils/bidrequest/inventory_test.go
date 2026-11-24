package bidrequest

import (
	"testing"

	"github.com/prebid/openrtb/v20/openrtb2"
)

func TestRequireInventoryXOR(t *testing.T) {
	if err := RequireInventory(nil); err != ErrNeedSiteOrApp {
		t.Fatalf("nil: %v", err)
	}
	if err := RequireInventory(&openrtb2.BidRequest{}); err != ErrNeedSiteOrApp {
		t.Fatalf("neither: %v", err)
	}
	if err := RequireInventory(&openrtb2.BidRequest{
		Site: &openrtb2.Site{},
		App:  &openrtb2.App{},
	}); err != ErrNeedSiteOrApp {
		t.Fatalf("both: %v", err)
	}
	if err := RequireInventory(&openrtb2.BidRequest{Site: &openrtb2.Site{}}); err != nil {
		t.Fatalf("site only: %v", err)
	}
	if err := RequireInventory(&openrtb2.BidRequest{App: &openrtb2.App{}}); err != nil {
		t.Fatalf("app only: %v", err)
	}
}

func TestIsInApp(t *testing.T) {
	if IsInApp(&openrtb2.BidRequest{Site: &openrtb2.Site{}}) {
		t.Fatal("site is not in-app")
	}
	if !IsInApp(&openrtb2.BidRequest{App: &openrtb2.App{}}) {
		t.Fatal("app is in-app")
	}
}
