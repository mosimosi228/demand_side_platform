package video

import (
	"context"

	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/categories"
)

// CheckAuctionCategories stops a mainstream auction when the site or app is adult.
func CheckAuctionCategories(_ context.Context, videoAuction *Auction) error {
	if categories.AdultOnMainstream(videoAuction.Auction.Categories, videoAuction.BidRequest) {
		return domain.ErrNoBid
	}

	return nil
}
