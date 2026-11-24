package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/trace"
	"ad-network/demand/internal/domain"
	"ad-network/demand/utils/categories"
)

// CheckAuctionCategories останавливает обычный аукцион, если сайт или приложение взрослые.
func CheckAuctionCategories(ctx context.Context, nativeAuction *Auction) error {
	if categories.AdultOnMainstream(nativeAuction.Auction.Categories, nativeAuction.BidRequest) {
		if tr := trace.From(ctx); tr != nil {
			reason := "Площадка передала категорию IAB25-3 (порно), а аукцион не принимает порно"
			tr.SetReason(reason)
			tr.DropAll(nativeAuction.CampaignBits, reason)
		}
		return domain.ErrNoBid
	}

	return nil
}
