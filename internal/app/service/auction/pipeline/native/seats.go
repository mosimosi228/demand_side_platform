package native

import (
	"context"

	"ad-network/demand/internal/app/service/auction/bid"
)

// CheckWSeat оставляет кампании, чей владелец есть в wseat.
func CheckWSeat(ctx context.Context, nativeAuction *Auction) error {
	nativeAuction.Campaigns, nativeAuction.CampaignBits = bid.ApplyWSeat(ctx, nativeAuction.BidRequest, nativeAuction.Campaigns)
	return nil
}

// CheckBSeat снимает кампании, чей владелец есть в bseat.
func CheckBSeat(ctx context.Context, nativeAuction *Auction) error {
	nativeAuction.Campaigns, nativeAuction.CampaignBits = bid.ApplyBSeat(ctx, nativeAuction.BidRequest, nativeAuction.Campaigns)
	return nil
}
