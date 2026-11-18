package display

import (
	"context"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/categories"
)

// CheckAuctionCategories stops a mainstream auction when the site or app is adult.
func CheckAuctionCategories(_ context.Context, displayAuction *Auction) error {
	if categories.AdultOnMainstream(displayAuction.Auction.Categories, displayAuction.BidRequest) {
		return domain.ErrNoBid
	}

	return nil
}
