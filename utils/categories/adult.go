package categories

import (
	"strings"

	"ad-network/demand/internal/domain"
	"github.com/prebid/openrtb/v20/openrtb2"
)

const adultCategory = "IAB25-3"

// AdultOnMainstream reports that an adult site or app is aimed at an auction without IAB25-3.
// IAB25-3 and any code under it, such as IAB25-3-1, are adult.
func AdultOnMainstream(auctionCategories domain.Categories, bidRequest *openrtb2.BidRequest) bool {
	if auctionHasAdult(auctionCategories) {
		return false
	}

	return siteOrAppAdult(bidRequest)
}

func auctionHasAdult(auctionCategories domain.Categories) bool {
	return auctionCategories&domain.CategoryIAB25_3 != 0
}

func siteOrAppAdult(bidRequest *openrtb2.BidRequest) bool {
	if bidRequest == nil {
		return false
	}

	if bidRequest.Site != nil && hasAdult(bidRequest.Site.Cat) {
		return true
	}

	if bidRequest.App != nil && hasAdult(bidRequest.App.Cat) {
		return true
	}

	return false
}

func hasAdult(requestCategories []string) bool {
	for _, category := range requestCategories {
		if category == adultCategory || strings.HasPrefix(category, adultCategory+"-") {
			return true
		}
	}

	return false
}
