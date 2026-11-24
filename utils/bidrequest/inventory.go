package bidrequest

import (
	"errors"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// ErrNeedSiteOrApp is returned when the request has neither site nor app, or both.
var ErrNeedSiteOrApp = errors.New("нужен ровно один объект site или app")

// RequireInventory checks OpenRTB site XOR app. An empty object still counts as present.
func RequireInventory(bidRequest *openrtb2.BidRequest) error {
	if bidRequest == nil {
		return ErrNeedSiteOrApp
	}
	hasSite := bidRequest.Site != nil
	hasApp := bidRequest.App != nil
	if hasSite == hasApp {
		return ErrNeedSiteOrApp
	}
	return nil
}

// IsInApp reports an in-app request. Call after RequireInventory: App present means in-app.
func IsInApp(bidRequest *openrtb2.BidRequest) bool {
	return bidRequest != nil && bidRequest.App != nil
}
