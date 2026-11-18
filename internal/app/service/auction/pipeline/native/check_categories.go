package native

import (
	"context"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/categories"
)

// CheckAuctionCategories stops a mainstream auction when the site or app is adult.
func CheckAuctionCategories(_ context.Context, nativeAuction *Auction) error {
	if categories.AdultOnMainstream(nativeAuction.Auction.Categories, nativeAuction.BidRequest) {
		return domain.ErrNoBid
	}

	return nil
}
