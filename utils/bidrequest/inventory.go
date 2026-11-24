package bidrequest

import (
	"errors"

	"github.com/prebid/openrtb/v20/openrtb2"
)

// ErrNeedSiteOrApp возвращается, если в запросе нет ни site, ни app, или есть оба.
var ErrNeedSiteOrApp = errors.New("нужен ровно один объект site или app")

// RequireInventory проверяет OpenRTB site XOR app. Пустой объект всё равно считается присутствующим.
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

// IsInApp сообщает in-app запрос. Вызывать после RequireInventory: есть App — in-app.
func IsInApp(bidRequest *openrtb2.BidRequest) bool {
	return bidRequest != nil && bidRequest.App != nil
}
