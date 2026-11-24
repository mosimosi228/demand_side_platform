package url

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/categories"
)

// CheckAuctionCategories stops a mainstream auction when the site or app is adult.
func CheckAuctionCategories(ctx context.Context, urlAuction *Auction) error {
	if categories.AdultOnMainstream(urlAuction.Auction.Categories, urlAuction.BidRequest) {
		if tr := trace.From(ctx); tr != nil {
			reason := "Площадка передала категорию IAB25-3 (порно), а аукцион не принимает порно"
			tr.SetReason(reason)
			tr.DropAll(urlAuction.CampaignBits, reason)
		}
		return domain.ErrNoBid
	}

	return nil
}
