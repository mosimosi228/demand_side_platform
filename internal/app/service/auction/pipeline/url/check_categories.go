package url

import (
	"context"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/categories"
)

// CheckAuctionCategories stops a mainstream auction when the site or app is adult.
func CheckAuctionCategories(_ context.Context, urlAuction *Auction) error {
	if categories.AdultOnMainstream(urlAuction.Auction.Categories, urlAuction.BidRequest) {
		return domain.ErrNoBid
	}

	return nil
}
